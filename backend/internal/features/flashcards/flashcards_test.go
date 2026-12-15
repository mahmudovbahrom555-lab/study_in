package flashcards

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

func TestNext_Schedule(t *testing.T) {
	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	r := newReview(uuid.New(), uuid.New())

	r = next(r, GradeGood, now)
	if r.IntervalDays != 1 || !r.DueAt.Equal(now.AddDate(0, 0, 1)) {
		t.Fatalf("first good: %+v", r)
	}
	r = next(r, GradeGood, now)
	if r.IntervalDays != 3 {
		t.Fatalf("second good: %d", r.IntervalDays)
	}
	r = next(r, GradeGood, now)
	if r.IntervalDays != 8 { // 3 × 2.5 → 7.5 → 8
		t.Fatalf("third good: %d", r.IntervalDays)
	}
	r = next(r, GradeAgain, now)
	if r.IntervalDays != 0 || r.Reps != 0 || r.Lapses != 1 || !r.DueAt.Equal(now.Add(10*time.Minute)) {
		t.Fatalf("again: %+v", r)
	}
	if r.Ease >= startEase {
		t.Errorf("ease did not drop: %v", r.Ease)
	}
	r = next(r, GradeHard, now)
	if r.IntervalDays != 1 {
		t.Errorf("hard after again: %d", r.IntervalDays)
	}

	e := next(newReview(uuid.New(), uuid.New()), GradeEasy, now)
	if e.IntervalDays != 4 || e.Ease <= startEase {
		t.Errorf("first easy: %+v", e)
	}
	for i := 0; i < 20; i++ {
		e = next(e, GradeEasy, now)
	}
	if e.IntervalDays != maxInterval {
		t.Errorf("interval not capped: %d", e.IntervalDays)
	}
}

func TestParseDeck(t *testing.T) {
	got, skipped := parseDeck("1. apple = olma\n2) book — kitob\n- water - suv\n10 apples = 10 ta olma\nno separator here\napple = olma (again)\n\n  cat=mushuk\napple= яблоко\ndog\tit\nwell-known word")
	// «apple= яблоко» — повтор apple, пропущен молча; «cat=mushuk» и табуляция —
	// карточки (так вставляют из заметок и Excel); тире без пробелов — не разделитель.
	want := []parsedCard{{"apple", "olma"}, {"book", "kitob"}, {"water", "suv"}, {"10 apples", "10 ta olma"}, {"cat", "mushuk"}, {"dog", "it"}}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	if skipped != 2 { // «no separator here», «well-known word»
		t.Errorf("skipped %d, want 2", skipped)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%d: %+v, want %+v", i, got[i], want[i])
		}
	}
}

// ─── сервис ──────────────────────────────────────────────────────────────────

type memGroups struct {
	group   *domain.Group
	members map[uuid.UUID]bool
}

func (m memGroups) GetGroupByID(_ context.Context, id uuid.UUID) (*domain.Group, error) {
	if m.group.ID == id {
		return m.group, nil
	}
	return nil, nil
}
func (m memGroups) GetMember(_ context.Context, _ uuid.UUID, user uuid.UUID) (*domain.GroupMember, error) {
	if m.members[user] {
		return &domain.GroupMember{StudentID: user}, nil
	}
	return nil, nil
}

type memRepo struct {
	decks   map[uuid.UUID]*domain.Deck
	cards   []*domain.Card
	reviews map[[2]uuid.UUID]*domain.CardReview
}

func (m *memRepo) CreateDeck(_ context.Context, d *domain.Deck, cs []*domain.Card) error {
	m.decks[d.ID] = d
	m.cards = append(m.cards, cs...)
	return nil
}
func (m *memRepo) ListDecks(_ context.Context, g uuid.UUID) ([]*domain.Deck, error) {
	var out []*domain.Deck
	for _, d := range m.decks {
		if d.GroupID == g {
			out = append(out, d)
		}
	}
	return out, nil
}
func (m *memRepo) GetDeck(_ context.Context, id uuid.UUID) (*domain.Deck, error) {
	return m.decks[id], nil
}
func (m *memRepo) DeleteDeck(_ context.Context, id uuid.UUID) error { delete(m.decks, id); return nil }
func (m *memRepo) CountCards(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]int, error) {
	out := map[uuid.UUID]int{}
	for _, c := range m.cards {
		out[c.DeckID]++
	}
	return out, nil
}
func (m *memRepo) ListCards(_ context.Context, d uuid.UUID) ([]*domain.Card, error) {
	var out []*domain.Card
	for _, c := range m.cards {
		if c.DeckID == d {
			out = append(out, c)
		}
	}
	return out, nil
}
func (m *memRepo) StudentStats(_ context.Context, ids []uuid.UUID, s uuid.UUID, now time.Time) (map[uuid.UUID]StudentStats, error) {
	out := map[uuid.UUID]StudentStats{}
	for _, c := range m.cards {
		st := out[c.DeckID]
		switch r := m.reviews[[2]uuid.UUID{c.ID, s}]; {
		case r == nil:
			st.New++
		case !r.DueAt.After(now):
			st.Due++
		}
		if r := m.reviews[[2]uuid.UUID{c.ID, s}]; r != nil && r.IntervalDays >= domain.CardLearnedDays {
			st.Learned++
		}
		out[c.DeckID] = st
	}
	return out, nil
}
func (m *memRepo) TeacherStats(context.Context, []uuid.UUID) (map[uuid.UUID]TeacherStats, error) {
	return map[uuid.UUID]TeacherStats{}, nil
}
func (m *memRepo) StudyCards(_ context.Context, d, s uuid.UUID, now time.Time, newLimit int) ([]*domain.Card, error) {
	var out []*domain.Card
	fresh := 0
	for _, c := range m.cards {
		if c.DeckID != d {
			continue
		}
		r := m.reviews[[2]uuid.UUID{c.ID, s}]
		if r == nil && fresh < newLimit {
			fresh++
			out = append(out, c)
		} else if r != nil && !r.DueAt.After(now) {
			out = append(out, c)
		}
	}
	return out, nil
}
func (m *memRepo) GetCard(_ context.Context, id uuid.UUID) (*domain.Card, error) {
	for _, c := range m.cards {
		if c.ID == id {
			return c, nil
		}
	}
	return nil, nil
}
func (m *memRepo) GetReview(_ context.Context, c, s uuid.UUID) (*domain.CardReview, error) {
	return m.reviews[[2]uuid.UUID{c, s}], nil
}
func (m *memRepo) SaveReview(_ context.Context, r *domain.CardReview) error {
	cp := *r
	m.reviews[[2]uuid.UUID{r.CardID, r.StudentID}] = &cp
	return nil
}

func TestService_TutorCreatesStudentLearns(t *testing.T) {
	ctx := context.Background()
	teacher, student, outsider := uuid.New(), uuid.New(), uuid.New()
	g := &domain.Group{ID: uuid.New(), TeacherID: teacher}
	repo := &memRepo{decks: map[uuid.UUID]*domain.Deck{}, reviews: map[[2]uuid.UUID]*domain.CardReview{}}
	svc := NewService(repo, memGroups{group: g, members: map[uuid.UUID]bool{student: true}})
	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return now }

	if _, err := svc.CreateDeck(ctx, g.ID, student, "Food", "apple = olma"); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("student created a deck: %v", err)
	}
	if _, err := svc.CreateDeck(ctx, g.ID, teacher, "Food", "nothing useful"); !errors.Is(err, domain.ErrValidation) {
		t.Errorf("empty deck: %v", err)
	}
	c, err := svc.CreateDeck(ctx, g.ID, teacher, "Food", "apple = olma\nbread = non")
	if err != nil || c.Cards != 2 {
		t.Fatalf("create: %v %+v", err, c)
	}
	d := c.Deck
	if _, err := svc.Study(ctx, g.ID, d.ID, outsider); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("outsider studies: %v", err)
	}
	if _, err := svc.Study(ctx, g.ID, d.ID, teacher); !errors.Is(err, domain.ErrForbidden) {
		t.Errorf("teacher studies: %v", err)
	}

	cards, err := svc.Study(ctx, g.ID, d.ID, student)
	if err != nil || len(cards) != 2 {
		t.Fatalf("study: %v %d", err, len(cards))
	}
	if _, err := svc.Review(ctx, g.ID, d.ID, student, cards[0].ID, "maybe"); !errors.Is(err, domain.ErrValidation) {
		t.Errorf("bad grade: %v", err)
	}
	if _, err := svc.Review(ctx, g.ID, d.ID, student, cards[0].ID, GradeGood); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Review(ctx, g.ID, d.ID, student, cards[1].ID, GradeAgain); err != nil {
		t.Fatal(err)
	}

	views, err := svc.ListDecks(ctx, g.ID, student)
	if err != nil || views[0].Student == nil {
		t.Fatalf("list: %v %+v", err, views)
	}
	if st := *views[0].Student; st.New != 0 || st.Due != 0 {
		t.Errorf("right after: %+v", st)
	}
	now = now.Add(11 * time.Minute) // «не помню» вернулось через 10 минут
	again, _ := svc.Study(ctx, g.ID, d.ID, student)
	if len(again) != 1 || again[0].ID != cards[1].ID {
		t.Errorf("after 11 min: %+v", again)
	}
}

type memXP struct{ total int }

func (m *memXP) AwardXP(_ context.Context, _ uuid.UUID, amount int, _ string) error {
	m.total += amount
	return nil
}

func TestService_XPOnlyForDueCards(t *testing.T) {
	ctx := context.Background()
	teacher, student := uuid.New(), uuid.New()
	g := &domain.Group{ID: uuid.New(), TeacherID: teacher}
	repo := &memRepo{decks: map[uuid.UUID]*domain.Deck{}, reviews: map[[2]uuid.UUID]*domain.CardReview{}}
	xp := &memXP{}
	svc := NewService(repo, memGroups{group: g, members: map[uuid.UUID]bool{student: true}}).WithXP(xp)
	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return now }
	c, err := svc.CreateDeck(ctx, g.ID, teacher, "Food", "apple = olma")
	if err != nil {
		t.Fatal(err)
	}
	d := c.Deck
	card := repo.cards[0]

	review := func() *domain.CardReview {
		t.Helper()
		r, err := svc.Review(ctx, g.ID, d.ID, student, card.ID, GradeGood)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	review()      // новая карточка
	r := review() // раньше срока — без очков
	if xp.total != domain.XPCardReviewed {
		t.Fatalf("new + early: %d XP, want %d", xp.total, domain.XPCardReviewed)
	}
	now = r.DueAt // срок пришёл
	review()
	if xp.total != 2*domain.XPCardReviewed {
		t.Errorf("due card: %d XP, want %d", xp.total, 2*domain.XPCardReviewed)
	}
}
