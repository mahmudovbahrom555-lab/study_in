// Package flashcards — карточки слов с интервальным повторением (как DuoCards):
// репетитор вставляет колоду текстом, каждый ученик учит её по своему
// расписанию, репетитор видит, сколько выучено.
package flashcards

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

// StudentStats — колода глазами ученика.
type StudentStats struct {
	Due     int `db:"due"`     // повторить сейчас
	New     int `db:"new"`     // ещё не видел
	Learned int `db:"learned"` // следующий повтор через неделю и больше
}

// TeacherStats — колода глазами репетитора.
type TeacherStats struct {
	Students   int     `db:"students"`    // сколько учеников начали
	LearnedPct float64 `db:"learned_pct"` // доля выученных карточек у начавших, 0–100
}

type Repository interface {
	CreateDeck(ctx context.Context, d *domain.Deck, cards []*domain.Card) error
	ListDecks(ctx context.Context, groupID uuid.UUID) ([]*domain.Deck, error)
	GetDeck(ctx context.Context, id uuid.UUID) (*domain.Deck, error)
	DeleteDeck(ctx context.Context, id uuid.UUID) error
	CountCards(ctx context.Context, deckIDs []uuid.UUID) (map[uuid.UUID]int, error)
	ListCards(ctx context.Context, deckID uuid.UUID) ([]*domain.Card, error)
	StudentStats(ctx context.Context, deckIDs []uuid.UUID, studentID uuid.UUID, now time.Time) (map[uuid.UUID]StudentStats, error)
	TeacherStats(ctx context.Context, deckIDs []uuid.UUID) (map[uuid.UUID]TeacherStats, error)
	// StudyCards — карточки к повтору (срок подошёл) и до newLimit новых.
	StudyCards(ctx context.Context, deckID, studentID uuid.UUID, now time.Time, newLimit int) ([]*domain.Card, error)
	GetCard(ctx context.Context, id uuid.UUID) (*domain.Card, error)
	GetReview(ctx context.Context, cardID, studentID uuid.UUID) (*domain.CardReview, error)
	SaveReview(ctx context.Context, r *domain.CardReview) error
}

// GroupChecker — доступ к группе.
type GroupChecker interface {
	GetGroupByID(ctx context.Context, id uuid.UUID) (*domain.Group, error)
	GetMember(ctx context.Context, groupID, userID uuid.UUID) (*domain.GroupMember, error)
}

// XPAwarder — очки ученику за занятие (модуль ai): засчитывает день в серию.
type XPAwarder interface {
	AwardXP(ctx context.Context, studentID uuid.UUID, amount int, reason string) error
}

// newPerSession — сколько новых слов за один подход: больше — не запомнится.
const newPerSession = 20

type Service struct {
	repo   Repository
	groups GroupChecker
	xp     XPAwarder // nil — без очков
	now    func() time.Time
}

// WithXP начисляет ученику очки за карточки, которым пришёл срок.
func (s *Service) WithXP(x XPAwarder) *Service {
	s.xp = x
	return s
}

func NewService(repo Repository, groups GroupChecker) *Service {
	return &Service{repo: repo, groups: groups, now: time.Now}
}

var (
	errNoCards = domain.NewError("DECK_EMPTY", "write words as «apple = olma», one per line", domain.ErrValidation)
	errGrade   = domain.NewError("VALIDATION", "grade must be again, hard, good or easy", domain.ErrValidation)
)

// access — учитель группы или её ученик; isOwner — это учитель.
func (s *Service) access(ctx context.Context, groupID, userID uuid.UUID) (isOwner bool, err error) {
	g, err := s.groups.GetGroupByID(ctx, groupID)
	if err != nil {
		return false, fmt.Errorf("flashcards.access group: %w", err)
	}
	if g == nil {
		return false, domain.ErrNotFound
	}
	if g.TeacherID == userID {
		return true, nil
	}
	m, err := s.groups.GetMember(ctx, groupID, userID)
	if err != nil {
		return false, fmt.Errorf("flashcards.access member: %w", err)
	}
	if m == nil {
		return false, domain.ErrForbidden
	}
	return false, nil
}

// deckIn — колода есть в этой группе и видна вызывающему; isOwner — он
// репетитор группы.
func (s *Service) deckIn(ctx context.Context, groupID, deckID, userID uuid.UUID) (isOwner bool, err error) {
	owner, err := s.access(ctx, groupID, userID)
	if err != nil {
		return false, err
	}
	d, err := s.repo.GetDeck(ctx, deckID)
	if err != nil {
		return false, err
	}
	if d == nil || d.GroupID != groupID {
		return false, domain.ErrNotFound
	}
	return owner, nil
}

// CreatedDeck — новая колода: сколько карточек вошло и сколько строк текста
// не удалось понять.
type CreatedDeck struct {
	Deck    *domain.Deck
	Cards   int
	Skipped int
}

// CreateDeck — колода из текста: строки «слово = перевод».
func (s *Service) CreateDeck(ctx context.Context, groupID, teacherID uuid.UUID, title, text string) (*CreatedDeck, error) {
	owner, err := s.access(ctx, groupID, teacherID)
	if err != nil {
		return nil, err
	}
	if !owner {
		return nil, domain.ErrForbidden
	}
	parsed, skipped := parseDeck(text)
	if len(parsed) == 0 {
		return nil, errNoCards
	}
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, domain.NewError("VALIDATION", "title is required", domain.ErrValidation)
	}
	d := &domain.Deck{ID: uuid.New(), GroupID: groupID, TeacherID: teacherID, Title: title, CreatedAt: s.now()}
	cards := make([]*domain.Card, len(parsed))
	for i, p := range parsed {
		cards[i] = &domain.Card{ID: uuid.New(), DeckID: d.ID, Front: p.front, Back: p.back, Position: i}
	}
	if err := s.repo.CreateDeck(ctx, d, cards); err != nil {
		return nil, err
	}
	return &CreatedDeck{Deck: d, Cards: len(cards), Skipped: skipped}, nil
}

// DeckView — колода в списке: число карточек и статистика по роли.
type DeckView struct {
	Deck    *domain.Deck
	Cards   int
	Student *StudentStats
	Teacher *TeacherStats
}

func (s *Service) ListDecks(ctx context.Context, groupID, userID uuid.UUID) ([]DeckView, error) {
	owner, err := s.access(ctx, groupID, userID)
	if err != nil {
		return nil, err
	}
	decks, err := s.repo.ListDecks(ctx, groupID)
	if err != nil {
		return nil, err
	}
	ids := make([]uuid.UUID, len(decks))
	for i, d := range decks {
		ids[i] = d.ID
	}
	counts, err := s.repo.CountCards(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]DeckView, len(decks))
	for i, d := range decks {
		out[i] = DeckView{Deck: d, Cards: counts[d.ID]}
	}
	if len(ids) == 0 {
		return out, nil
	}
	if owner {
		stats, err := s.repo.TeacherStats(ctx, ids)
		if err != nil {
			return nil, err
		}
		for i := range out {
			st := stats[out[i].Deck.ID]
			out[i].Teacher = &st
		}
		return out, nil
	}
	stats, err := s.repo.StudentStats(ctx, ids, userID, s.now())
	if err != nil {
		return nil, err
	}
	for i := range out {
		st := stats[out[i].Deck.ID]
		out[i].Student = &st
	}
	return out, nil
}

// Cards — все карточки колоды (репетитору — посмотреть, что в ней).
func (s *Service) Cards(ctx context.Context, groupID, deckID, userID uuid.UUID) ([]*domain.Card, error) {
	if _, err := s.deckIn(ctx, groupID, deckID, userID); err != nil {
		return nil, err
	}
	return s.repo.ListCards(ctx, deckID)
}

func (s *Service) DeleteDeck(ctx context.Context, groupID, deckID, teacherID uuid.UUID) error {
	owner, err := s.deckIn(ctx, groupID, deckID, teacherID)
	if err != nil {
		return err
	}
	if !owner {
		return domain.ErrForbidden
	}
	return s.repo.DeleteDeck(ctx, deckID)
}

// Study — что учить сейчас: сначала слова, которым пора, потом новые;
// порядок перемешан, чтобы не запоминать слово по соседям.
func (s *Service) Study(ctx context.Context, groupID, deckID, studentID uuid.UUID) ([]*domain.Card, error) {
	if owner, err := s.deckIn(ctx, groupID, deckID, studentID); err != nil {
		return nil, err
	} else if owner {
		return nil, domain.ErrForbidden // учат ученики; репетитору — список карточек
	}
	cards, err := s.repo.StudyCards(ctx, deckID, studentID, s.now(), newPerSession)
	if err != nil {
		return nil, err
	}
	rand.Shuffle(len(cards), func(i, j int) { cards[i], cards[j] = cards[j], cards[i] })
	return cards, nil
}

// Review — самооценка ученика по карточке; возвращает новое расписание.
func (s *Service) Review(ctx context.Context, groupID, deckID, studentID, cardID uuid.UUID, g Grade) (*domain.CardReview, error) {
	if !g.valid() {
		return nil, errGrade
	}
	if owner, err := s.deckIn(ctx, groupID, deckID, studentID); err != nil {
		return nil, err
	} else if owner {
		return nil, domain.ErrForbidden
	}
	card, err := s.repo.GetCard(ctx, cardID)
	if err != nil {
		return nil, err
	}
	if card == nil || card.DeckID != deckID {
		return nil, domain.ErrNotFound
	}
	prev, err := s.repo.GetReview(ctx, cardID, studentID)
	if err != nil {
		return nil, err
	}
	now := s.now()
	r := newReview(cardID, studentID)
	if prev != nil {
		r = *prev
	}
	// Очки — за новую карточку или ту, которой пришёл срок: повторять одну и
	// ту же раньше срока ради очков бессмысленно.
	due := prev == nil || !prev.DueAt.After(now)
	r = next(r, g, now)
	if err := s.repo.SaveReview(ctx, &r); err != nil {
		return nil, err
	}
	if due && s.xp != nil {
		if err := s.xp.AwardXP(ctx, studentID, domain.XPCardReviewed, "card"); err != nil {
			slog.WarnContext(ctx, "award xp failed", slog.String("reason", "card"), slog.Any("err", err))
		}
	}
	return &r, nil
}
