package live

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/grades"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/realtime"
)

type fakes struct {
	mu      sync.Mutex
	group   *domain.Group
	members []*domain.GroupMemberDetail
	quiz    *domain.Quiz
	qs      []*domain.Question
	opts    map[uuid.UUID][]*domain.Option
	events  []sent
	grades  map[uuid.UUID]float64
	xp      map[uuid.UUID]int
	answers int
}

type sent struct {
	to    uuid.UUID // группа или пользователь
	event realtime.Event
}

func (f *fakes) GetGroupByID(context.Context, uuid.UUID) (*domain.Group, error) { return f.group, nil }
func (f *fakes) ListMembers(context.Context, uuid.UUID) ([]*domain.GroupMemberDetail, error) {
	return f.members, nil
}
func (f *fakes) GetQuizByID(context.Context, uuid.UUID) (*domain.Quiz, error) { return f.quiz, nil }
func (f *fakes) ListQuestions(context.Context, uuid.UUID) ([]*domain.Question, error) {
	return f.qs, nil
}
func (f *fakes) ListOptions(_ context.Context, q uuid.UUID) ([]*domain.Option, error) {
	return f.opts[q], nil
}
func (f *fakes) PublishGroup(_ context.Context, g uuid.UUID, e realtime.Event) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.events = append(f.events, sent{g, e})
}
func (f *fakes) PublishUser(_ context.Context, u uuid.UUID, e realtime.Event) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.events = append(f.events, sent{u, e})
}
func (f *fakes) CreateGrade(_ context.Context, _, _ uuid.UUID, req grades.CreateGradeRequest) (*domain.Grade, error) {
	f.grades[req.StudentID] = *req.Value
	return &domain.Grade{}, nil
}
func (f *fakes) AwardXP(_ context.Context, s uuid.UUID, n int, _ string) error {
	f.xp[s] += n
	return nil
}
func (f *fakes) CreateSession(context.Context, *domain.LiveSession) error { return nil }
func (f *fakes) SaveAnswer(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, domain.LiveAnswer) error {
	f.answers++
	return nil
}
func (f *fakes) EndSession(context.Context, uuid.UUID, time.Time) error { return nil }
func (f *fakes) MarkSaved(context.Context, uuid.UUID, time.Time) error  { return nil }

// last — последнее событие такого типа этому адресату.
func (f *fakes) last(to uuid.UUID, typ string) (realtime.Event, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := len(f.events) - 1; i >= 0; i-- {
		if f.events[i].to == to && f.events[i].event.Type == typ {
			return f.events[i].event, true
		}
	}
	return realtime.Event{}, false
}

func setup(t *testing.T) (*Service, *fakes, uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	teacher, ali, bek := uuid.New(), uuid.New(), uuid.New()
	f := &fakes{
		group:  &domain.Group{ID: uuid.New(), TeacherID: teacher},
		grades: map[uuid.UUID]float64{}, xp: map[uuid.UUID]int{},
		opts: map[uuid.UUID][]*domain.Option{},
	}
	f.quiz = &domain.Quiz{ID: uuid.New(), GroupID: f.group.ID, Title: "Present Simple", IsPublished: true}
	for _, m := range []struct {
		id   uuid.UUID
		name string
	}{{ali, "Ali Valiyev"}, {bek, "Bek Karimov"}} {
		f.members = append(f.members, &domain.GroupMemberDetail{GroupMember: domain.GroupMember{StudentID: m.id}, Name: m.name})
	}
	// два вопроса с выбором и один «впишите ответ» — в живом тесте его нет
	for i := 0; i < 2; i++ {
		q := &domain.Question{ID: uuid.New(), Body: "Q", Kind: domain.QuestionSingle}
		f.qs = append(f.qs, q)
		f.opts[q.ID] = []*domain.Option{{ID: uuid.New(), Body: "right", IsCorrect: true}, {ID: uuid.New(), Body: "wrong"}}
	}
	f.qs = append(f.qs, &domain.Question{ID: uuid.New(), Body: "type it", Kind: domain.QuestionText})
	svc := NewService(f, f, f, f, f, f)
	return svc, f, teacher, ali, bek
}

func right(f *fakes, i int) string { return f.opts[f.qs[i].ID][0].ID.String() }
func wrong(f *fakes, i int) string { return f.opts[f.qs[i].ID][1].ID.String() }

func TestService_WholeGame(t *testing.T) {
	ctx := context.Background()
	svc, f, teacher, ali, bek := setup(t)
	s, err := svc.Create(ctx, teacher, f.group.ID, f.quiz.ID, 20, true)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := f.last(f.group.ID, "live.started"); !ok {
		t.Fatal("the group was not told a live quiz started")
	}
	for _, st := range []uuid.UUID{ali, bek} {
		if _, err := svc.Join(ctx, s.ID, st); err != nil {
			t.Fatal(err)
		}
	}
	if a, _ := svc.Active(ctx, f.group.ID, ali); a == nil || a.ID != s.ID {
		t.Fatal("a student opening the group finds the running game")
	}
	if _, err := svc.Active(ctx, f.group.ID, uuid.New()); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("a stranger doesn't: %v", err)
	}
	if err := svc.Next(ctx, s.ID, ali); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("a student can't run the game: %v", err)
	}
	if err := svc.Next(ctx, s.ID, teacher); err != nil {
		t.Fatal(err)
	}
	q, _ := f.last(f.group.ID, "live.question")
	if qv := q.Data.(*questionView); qv.Total != 2 || len(qv.Options) != 2 {
		t.Fatalf("the text question is left out, options shown: %+v", qv)
	}

	_ = svc.Answer(ctx, s.ID, ali, right(f, 0))
	if sn, _ := svc.State(ctx, s.ID, teacher); sn.AnsweredCount != 1 || len(sn.Players) != 2 {
		t.Fatalf("tutor's snapshot after reconnect: %+v", sn)
	}
	if _, ok := f.last(f.group.ID, "live.reveal"); ok {
		t.Fatal("revealed before everyone answered")
	}
	_ = svc.Answer(ctx, s.ID, bek, wrong(f, 0))
	rv, ok := f.last(f.group.ID, "live.reveal")
	if !ok {
		t.Fatal("all answered — the question closes early")
	}
	if l := rv.Data.(*revealView).Leaders; len(l) != 2 || l[0].Name != "Ali" {
		t.Fatalf("leaders on the shared screen, first names only: %+v", l)
	}
	you, _ := f.last(bek, "live.you")
	if d := you.Data.(map[string]any); d["place"] != 2 || d["correct"] != false {
		t.Fatalf("each student sees their own place: %+v", d)
	}

	_ = svc.Next(ctx, s.ID, teacher)
	_ = svc.Answer(ctx, s.ID, ali, right(f, 1))
	_ = svc.Reveal(ctx, s.ID, teacher) // Бек не ответил — репетитор закрыл сам
	_ = svc.Next(ctx, s.ID, teacher)   // вопросов больше нет — конец
	if _, ok := f.last(f.group.ID, "live.ended"); !ok {
		t.Fatal("no end event")
	}
	if a, _ := svc.Active(ctx, f.group.ID, ali); a != nil {
		t.Fatal("an ended game is not active")
	}
	if err := svc.End(ctx, s.ID, teacher); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("ending twice: %v", err)
	}
	if f.xp[ali] != 2*domain.XPQuizCorrect || f.xp[bek] != 0 {
		t.Fatalf("XP once, for right answers: %v", f.xp)
	}
	if f.answers != 3 {
		t.Fatalf("answers saved: %d", f.answers)
	}

	if sn, _ := svc.State(ctx, s.ID, teacher); sn.Reveal == nil || len(sn.Reveal.Leaders) != 2 {
		t.Fatalf("leaders after the end, for a reconnecting tutor: %+v", sn)
	}
	if err := svc.Save(ctx, s.ID, teacher); err != nil {
		t.Fatal(err)
	}
	if f.grades[ali] != 100 || f.grades[bek] != 0 {
		t.Fatalf("gradebook: %v", f.grades)
	}
	if err := svc.Save(ctx, s.ID, teacher); err == nil {
		t.Fatal("saved to the gradebook twice")
	}
}

func TestService_RankingOffAndStrangers(t *testing.T) {
	ctx := context.Background()
	svc, f, teacher, ali, _ := setup(t)
	s, _ := svc.Create(ctx, teacher, f.group.ID, f.quiz.ID, 10, false)
	_, _ = svc.Join(ctx, s.ID, ali)
	_ = svc.Next(ctx, s.ID, teacher)
	_ = svc.Answer(ctx, s.ID, ali, right(f, 0))
	rv, _ := f.last(f.group.ID, "live.reveal")
	if l := rv.Data.(*revealView).Leaders; l != nil {
		t.Fatalf("ranking off — no leaders on the shared screen: %+v", l)
	}
	if _, err := svc.Join(ctx, s.ID, uuid.New()); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("not in the group: %v", err)
	}
	if _, err := svc.Create(ctx, teacher, f.group.ID, f.quiz.ID, 15, true); err == nil {
		t.Fatal("only 10/20/30/60 seconds")
	}
}

// Репетитор начал, вышел и начал снова: прежняя игра заканчивается, ученики
// попадают в новую (раньше «активной» была любая из двух — наугад).
func TestService_StartAgainEndsTheOpenGame(t *testing.T) {
	ctx := context.Background()
	svc, f, teacher, ali, _ := setup(t)
	first, err := svc.Create(ctx, teacher, f.group.ID, f.quiz.ID, 20, true)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = svc.Join(ctx, first.ID, ali)
	second, err := svc.Create(ctx, teacher, f.group.ID, f.quiz.ID, 20, true)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 20; i++ {
		a, err := svc.Active(ctx, f.group.ID, ali)
		if err != nil || a == nil || a.ID != second.ID {
			t.Fatalf("active must be the new game: %+v %v", a, err)
		}
	}
	st, err := svc.State(ctx, first.ID, ali)
	if err != nil {
		t.Fatal(err)
	}
	if st.Phase != PhaseEnded {
		t.Fatalf("the old game is still open: %s", st.Phase)
	}
}
