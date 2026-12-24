package dictionary

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

type fakeRepo struct {
	words []*domain.StudentWord
	cache map[string]*Lookup
}

func (f *fakeRepo) CachedLookup(_ context.Context, word, lang string) (*Lookup, error) {
	return f.cache[word+"|"+lang], nil
}
func (f *fakeRepo) SaveLookup(_ context.Context, word, lang string, l *Lookup) error {
	if f.cache == nil {
		f.cache = map[string]*Lookup{}
	}
	if f.cache[word+"|"+lang] == nil {
		f.cache[word+"|"+lang] = l
	}
	return nil
}

func (f *fakeRepo) Add(_ context.Context, w *domain.StudentWord) error {
	for _, o := range f.words {
		if o.StudentID == w.StudentID && strings.EqualFold(o.Word, w.Word) {
			return ErrWordExists
		}
	}
	f.words = append(f.words, w)
	return nil
}
func (f *fakeRepo) List(_ context.Context, id uuid.UUID) ([]*domain.StudentWord, error) {
	var out []*domain.StudentWord
	for _, w := range f.words {
		if w.StudentID == id {
			out = append(out, w)
		}
	}
	return out, nil
}
func (f *fakeRepo) Count(ctx context.Context, id uuid.UUID) (int, error) {
	ws, _ := f.List(ctx, id)
	return len(ws), nil
}
func (f *fakeRepo) Delete(_ context.Context, id, studentID uuid.UUID) (bool, error) {
	for i, w := range f.words {
		if w.ID == id && w.StudentID == studentID {
			f.words = append(f.words[:i], f.words[i+1:]...)
			return true, nil
		}
	}
	return false, nil
}
func (f *fakeRepo) SaveProgress(context.Context, *domain.StudentWord) error { return nil }
func (f *fakeRepo) Update(_ context.Context, w *domain.StudentWord) error {
	for _, o := range f.words {
		if o != w && o.StudentID == w.StudentID && strings.EqualFold(o.Word, w.Word) {
			return ErrWordExists
		}
	}
	return nil
}
func (f *fakeRepo) Summaries(_ context.Context, ids []uuid.UUID, since time.Time) (map[uuid.UUID]Summary, error) {
	out := map[uuid.UUID]Summary{}
	for _, w := range f.words {
		s := out[w.StudentID]
		s.Words++
		if w.LearnedAt != nil {
			s.Learned++
		}
		out[w.StudentID] = s
	}
	return out, nil
}
func (f *fakeRepo) Weeks(context.Context, []uuid.UUID, time.Time) ([]Week, error) { return nil, nil }

type fakeGroups struct {
	group   *domain.Group
	members []*domain.GroupMemberDetail
}

func (f fakeGroups) GetGroupByID(context.Context, uuid.UUID) (*domain.Group, error) {
	return f.group, nil
}
func (f fakeGroups) GetMember(context.Context, uuid.UUID, uuid.UUID) (*domain.GroupMember, error) {
	return nil, nil
}
func (f fakeGroups) ListMembers(context.Context, uuid.UUID) ([]*domain.GroupMemberDetail, error) {
	return f.members, nil
}

// Полдень по Ташкенту 24 декабря; дни сдвигаются через env.at.
var start = time.Date(2026, 12, 24, 7, 0, 0, 0, time.UTC)

type env struct {
	svc     *Service
	repo    *fakeRepo
	student uuid.UUID
	at      time.Time
}

func newEnv() *env {
	e := &env{repo: &fakeRepo{}, student: uuid.New(), at: start}
	e.svc = NewService(e.repo, fakeGroups{})
	e.svc.now = func() time.Time { return e.at }
	return e
}

func (e *env) add(t *testing.T, word, tr string, decoys ...string) *WordView {
	t.Helper()
	v, err := e.svc.Add(context.Background(), e.student, word, tr, decoys)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func (e *env) answer(t *testing.T, id uuid.UUID, correct bool) WordView {
	t.Helper()
	vs, err := e.svc.Answers(context.Background(), e.student, []Answer{{ID: id, Correct: correct}})
	if err != nil || len(vs) != 1 {
		t.Fatalf("answers: %v %v", vs, err)
	}
	return vs[0]
}

func TestAdd_ValidatesAndRejectsDuplicates(t *testing.T) {
	e := newEnv()
	v := e.add(t, "  achieve ", " достигать ", "получать", "Достигать", "получать", "", "улучшать")
	if v.Word != "achieve" || v.Translation != "достигать" {
		t.Errorf("not trimmed: %+v", v.StudentWord)
	}
	if v.Decoys != "получать\nулучшать" {
		t.Errorf("decoys: %q (the translation itself and repeats are dropped)", v.Decoys)
	}
	if _, err := e.svc.Add(context.Background(), e.student, "Achieve", "добиваться", nil); !errors.Is(err, ErrWordExists) {
		t.Errorf("duplicate: %v", err)
	}
	if _, err := e.svc.Add(context.Background(), e.student, "go", "  ", nil); err == nil {
		t.Error("empty translation accepted")
	}
}

func TestLearned_ThreeCorrectDaysInARow(t *testing.T) {
	e := newEnv()
	w := e.add(t, "achieve", "достигать")

	if v := e.answer(t, w.ID, true); v.Percent != 33 || v.Learned {
		t.Fatalf("day 1: %d%% learned=%v", v.Percent, v.Learned)
	}
	// Второй верный ответ в тот же день серию не двигает.
	if v := e.answer(t, w.ID, true); v.Percent != 33 {
		t.Fatalf("same day again: %d%%", v.Percent)
	}
	e.at = start.AddDate(0, 0, 1)
	if v := e.answer(t, w.ID, true); v.Percent != 67 {
		t.Fatalf("day 2: %d%%", v.Percent)
	}
	e.at = start.AddDate(0, 0, 2)
	if v := e.answer(t, w.ID, true); v.Percent != 100 || !v.Learned {
		t.Fatalf("day 3: %d%% learned=%v", v.Percent, v.Learned)
	}
	// Ошибка — честно: серия с нуля, «выучено» снято.
	if v := e.answer(t, w.ID, false); v.Percent != 0 || v.Learned {
		t.Fatalf("after a mistake: %d%% learned=%v", v.Percent, v.Learned)
	}
}

func TestLearned_DayChangesAtTashkentMidnight(t *testing.T) {
	e := newEnv()
	w := e.add(t, "achieve", "достигать")
	e.at = time.Date(2026, 12, 24, 18, 30, 0, 0, time.UTC) // 23:30 в Ташкенте
	e.answer(t, w.ID, true)
	e.at = time.Date(2026, 12, 24, 19, 30, 0, 0, time.UTC) // 00:30 следующего дня
	if v := e.answer(t, w.ID, true); v.Percent != 67 {
		t.Fatalf("new day in Tashkent should count: %d%%", v.Percent)
	}
}

func TestRound_FiveWordsSevenChoices(t *testing.T) {
	e := newEnv()
	for _, p := range [][2]string{{"one", "один"}, {"two", "два"}, {"three", "три"}, {"four", "четыре"},
		{"five", "пять"}, {"six", "шесть"}} {
		e.add(t, p[0], p[1], "лишнее "+p[0], "один")
	}
	r, err := e.svc.NextRound(context.Background(), e.student)
	if err != nil || r == nil {
		t.Fatal(r, err)
	}
	if len(r.Words) != roundSize || len(r.Choices) != roundSize+roundDecoys {
		t.Fatalf("words %d, choices %d", len(r.Words), len(r.Choices))
	}
	seen := map[string]bool{}
	for _, c := range r.Choices {
		if seen[strings.ToLower(c)] {
			t.Errorf("repeated choice %q", c)
		}
		seen[strings.ToLower(c)] = true
	}
	for _, w := range r.Words {
		if !seen[strings.ToLower(w.Translation)] {
			t.Errorf("translation of %q is missing", w.Word)
		}
	}
}

func TestRound_SkipsWordsDoneToday(t *testing.T) {
	e := newEnv()
	a := e.add(t, "one", "один")
	e.add(t, "two", "два")
	e.add(t, "three", "три")
	e.answer(t, a.ID, true)
	r, _ := e.svc.NextRound(context.Background(), e.student)
	for _, w := range r.Words {
		if w.ID == a.ID {
			t.Error("a word answered right today came back the same day")
		}
	}
	// Одно слово — пар не составить.
	e2 := newEnv()
	e2.add(t, "one", "один")
	if r, _ := e2.svc.NextRound(context.Background(), e2.student); r != nil {
		t.Errorf("round with one word: %+v", r)
	}
}

func TestReport_OnlyTheGroupTutor(t *testing.T) {
	e := newEnv()
	teacher := uuid.New()
	w := e.add(t, "one", "один")
	e.add(t, "two", "два")
	for d := range 3 {
		e.at = start.AddDate(0, 0, d)
		e.answer(t, w.ID, true)
	}
	e.svc.groups = fakeGroups{
		group:   &domain.Group{TeacherID: teacher},
		members: []*domain.GroupMemberDetail{{GroupMember: domain.GroupMember{StudentID: e.student}, Name: "Ali"}},
	}
	rep, err := e.svc.Report(context.Background(), uuid.New(), teacher)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Students) != 1 || rep.Students[0].Words != 2 || rep.Students[0].Learned != 1 || rep.Students[0].Percent != 50 {
		t.Errorf("report: %+v", rep.Students)
	}
	if len(rep.Weeks) != weeksInReport {
		t.Errorf("weeks: %d", len(rep.Weeks))
	}
	if _, err := e.svc.Report(context.Background(), uuid.New(), uuid.New()); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("another tutor: %v", err)
	}
	if _, err := e.svc.StudentWords(context.Background(), uuid.New(), teacher, uuid.New()); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("a student outside the group: %v", err)
	}
}

type fakeTranslator struct {
	calls int
	err   error
}

func (f *fakeTranslator) Lookup(_ context.Context, _ uuid.UUID, _ domain.Role, word, lang string) (*Lookup, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	return &Lookup{Translations: []string{"достигать"}, Decoys: []string{"получать"}}, nil
}

func TestLookup_SharedBaseAsksAIOncePerWord(t *testing.T) {
	e := newEnv()
	tr := &fakeTranslator{}
	e.svc.WithTranslator(tr)
	ctx := context.Background()
	if _, err := e.svc.Lookup(ctx, e.student, domain.RoleStudent, "achieve", "ru"); err != nil {
		t.Fatal(err)
	}
	// Другой ученик, другое написание — из базы, без ИИ.
	l, err := e.svc.Lookup(ctx, uuid.New(), domain.RoleStudent, "  Achieve ", "ru")
	if err != nil || tr.calls != 1 || l.Translations[0] != "достигать" {
		t.Fatalf("calls %d, %+v, %v", tr.calls, l, err)
	}
	// Другой язык — отдельный перевод.
	if _, err := e.svc.Lookup(ctx, e.student, domain.RoleStudent, "achieve", "uz"); err != nil || tr.calls != 2 {
		t.Fatalf("uz: calls %d, %v", tr.calls, err)
	}
	// Ошибка ИИ не попадает в базу.
	bad := &fakeTranslator{err: errors.New("down")}
	e.svc.WithTranslator(bad)
	_, _ = e.svc.Lookup(ctx, e.student, domain.RoleStudent, "run", "ru")
	if _, ok := e.repo.cache["run|ru"]; ok {
		t.Error("a failed lookup was cached")
	}
}

func TestEdit_NewPairStartsFromZero(t *testing.T) {
	e := newEnv()
	ctx := context.Background()
	w := e.add(t, "bat", "летучая мышь", "кошка", "птица")
	e.add(t, "ball", "мяч")
	e.answer(t, w.ID, true)

	v, err := e.svc.Edit(ctx, e.student, w.ID, "bat", "бита")
	if err != nil {
		t.Fatal(err)
	}
	if v.Translation != "бита" || v.Percent != 0 || v.Decoys != "кошка\nптица" {
		t.Errorf("edited: %+v %d%%", v.StudentWord, v.Percent)
	}
	// Другое слово — «похожие» от старого не годятся.
	if v, _ = e.svc.Edit(ctx, e.student, w.ID, "bait", "наживка"); v.Decoys != "" {
		t.Errorf("decoys kept for a new word: %q", v.Decoys)
	}
	if _, err := e.svc.Edit(ctx, e.student, w.ID, "Ball", "мяч"); !errors.Is(err, ErrWordExists) {
		t.Errorf("duplicate: %v", err)
	}
	if _, err := e.svc.Edit(ctx, uuid.New(), w.ID, "bat", "бита"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("another student's word: %v", err)
	}
	if _, err := e.svc.Edit(ctx, e.student, w.ID, "bat", " "); err == nil {
		t.Error("empty translation accepted")
	}
}
