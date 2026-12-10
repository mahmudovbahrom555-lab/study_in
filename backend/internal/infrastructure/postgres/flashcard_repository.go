package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/flashcards"
)

type FlashcardRepository struct{ db *sqlx.DB }

func NewFlashcardRepository(db *sqlx.DB) *FlashcardRepository { return &FlashcardRepository{db: db} }

func (r *FlashcardRepository) CreateDeck(ctx context.Context, d *domain.Deck, cards []*domain.Card) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("FlashcardRepository.CreateDeck begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.NamedExecContext(ctx, `
		INSERT INTO decks (id, group_id, teacher_id, title, created_at)
		VALUES (:id, :group_id, :teacher_id, :title, :created_at)`, d); err != nil {
		return fmt.Errorf("FlashcardRepository.CreateDeck deck: %w", err)
	}
	if len(cards) > 0 {
		if _, err := tx.NamedExecContext(ctx, `
			INSERT INTO cards (id, deck_id, front, back, position)
			VALUES (:id, :deck_id, :front, :back, :position)`, cards); err != nil {
			return fmt.Errorf("FlashcardRepository.CreateDeck cards: %w", err)
		}
	}
	return tx.Commit()
}

func (r *FlashcardRepository) ListDecks(ctx context.Context, groupID uuid.UUID) ([]*domain.Deck, error) {
	var out []*domain.Deck
	if err := r.db.SelectContext(ctx, &out,
		`SELECT * FROM decks WHERE group_id = $1 ORDER BY created_at DESC`, groupID); err != nil {
		return nil, fmt.Errorf("FlashcardRepository.ListDecks: %w", err)
	}
	return out, nil
}

func (r *FlashcardRepository) GetDeck(ctx context.Context, id uuid.UUID) (*domain.Deck, error) {
	var d domain.Deck
	err := r.db.GetContext(ctx, &d, `SELECT * FROM decks WHERE id = $1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("FlashcardRepository.GetDeck: %w", err)
	}
	return &d, nil
}

func (r *FlashcardRepository) DeleteDeck(ctx context.Context, id uuid.UUID) error {
	if _, err := r.db.ExecContext(ctx, `DELETE FROM decks WHERE id = $1`, id); err != nil {
		return fmt.Errorf("FlashcardRepository.DeleteDeck: %w", err)
	}
	return nil
}

func (r *FlashcardRepository) CountCards(ctx context.Context, deckIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	out := map[uuid.UUID]int{}
	if len(deckIDs) == 0 {
		return out, nil
	}
	q, args, err := sqlx.In(`SELECT deck_id, COUNT(*) AS n FROM cards WHERE deck_id IN (?) GROUP BY deck_id`, deckIDs)
	if err != nil {
		return nil, err
	}
	var rows []struct {
		DeckID uuid.UUID `db:"deck_id"`
		N      int       `db:"n"`
	}
	if err := r.db.SelectContext(ctx, &rows, r.db.Rebind(q), args...); err != nil {
		return nil, fmt.Errorf("FlashcardRepository.CountCards: %w", err)
	}
	for _, row := range rows {
		out[row.DeckID] = row.N
	}
	return out, nil
}

func (r *FlashcardRepository) ListCards(ctx context.Context, deckID uuid.UUID) ([]*domain.Card, error) {
	var out []*domain.Card
	if err := r.db.SelectContext(ctx, &out,
		`SELECT * FROM cards WHERE deck_id = $1 ORDER BY position`, deckID); err != nil {
		return nil, fmt.Errorf("FlashcardRepository.ListCards: %w", err)
	}
	return out, nil
}

func (r *FlashcardRepository) StudentStats(ctx context.Context, deckIDs []uuid.UUID, studentID uuid.UUID, now time.Time) (map[uuid.UUID]flashcards.StudentStats, error) {
	q, args, err := sqlx.In(`
		SELECT c.deck_id,
		       COUNT(*) FILTER (WHERE cr.card_id IS NOT NULL AND cr.due_at <= ?) AS due,
		       COUNT(*) FILTER (WHERE cr.card_id IS NULL) AS new,
		       COUNT(*) FILTER (WHERE cr.interval_days >= ?) AS learned
		FROM cards c
		LEFT JOIN card_reviews cr ON cr.card_id = c.id AND cr.student_id = ?
		WHERE c.deck_id IN (?)
		GROUP BY c.deck_id`, now, domain.CardLearnedDays, studentID, deckIDs)
	if err != nil {
		return nil, err
	}
	var rows []struct {
		DeckID uuid.UUID `db:"deck_id"`
		flashcards.StudentStats
	}
	if err := r.db.SelectContext(ctx, &rows, r.db.Rebind(q), args...); err != nil {
		return nil, fmt.Errorf("FlashcardRepository.StudentStats: %w", err)
	}
	out := map[uuid.UUID]flashcards.StudentStats{}
	for _, row := range rows {
		out[row.DeckID] = row.StudentStats
	}
	return out, nil
}

func (r *FlashcardRepository) TeacherStats(ctx context.Context, deckIDs []uuid.UUID) (map[uuid.UUID]flashcards.TeacherStats, error) {
	q, args, err := sqlx.In(`
		WITH per_student AS (
			SELECT c.deck_id, cr.student_id,
			       COUNT(*) FILTER (WHERE cr.interval_days >= ?) AS learned
			FROM card_reviews cr JOIN cards c ON c.id = cr.card_id
			WHERE c.deck_id IN (?)
			GROUP BY c.deck_id, cr.student_id
		), sizes AS (
			SELECT deck_id, COUNT(*) AS total FROM cards WHERE deck_id IN (?) GROUP BY deck_id
		)
		SELECT p.deck_id, COUNT(*) AS students,
		       COALESCE(AVG(p.learned::float * 100 / NULLIF(s.total, 0)), 0) AS learned_pct
		FROM per_student p JOIN sizes s ON s.deck_id = p.deck_id
		GROUP BY p.deck_id`, domain.CardLearnedDays, deckIDs, deckIDs)
	if err != nil {
		return nil, err
	}
	var rows []struct {
		DeckID uuid.UUID `db:"deck_id"`
		flashcards.TeacherStats
	}
	if err := r.db.SelectContext(ctx, &rows, r.db.Rebind(q), args...); err != nil {
		return nil, fmt.Errorf("FlashcardRepository.TeacherStats: %w", err)
	}
	out := map[uuid.UUID]flashcards.TeacherStats{}
	for _, row := range rows {
		out[row.DeckID] = row.TeacherStats
	}
	return out, nil
}

func (r *FlashcardRepository) StudyCards(ctx context.Context, deckID, studentID uuid.UUID, now time.Time, newLimit int) ([]*domain.Card, error) {
	var out []*domain.Card
	err := r.db.SelectContext(ctx, &out, `
		(SELECT c.* FROM cards c
		   JOIN card_reviews cr ON cr.card_id = c.id AND cr.student_id = $2
		  WHERE c.deck_id = $1 AND cr.due_at <= $3)
		UNION ALL
		(SELECT c.* FROM cards c
		  WHERE c.deck_id = $1
		    AND NOT EXISTS (SELECT 1 FROM card_reviews cr WHERE cr.card_id = c.id AND cr.student_id = $2)
		  ORDER BY c.position LIMIT $4)`, deckID, studentID, now, newLimit)
	if err != nil {
		return nil, fmt.Errorf("FlashcardRepository.StudyCards: %w", err)
	}
	return out, nil
}

func (r *FlashcardRepository) GetCard(ctx context.Context, id uuid.UUID) (*domain.Card, error) {
	var c domain.Card
	err := r.db.GetContext(ctx, &c, `SELECT * FROM cards WHERE id = $1`, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("FlashcardRepository.GetCard: %w", err)
	}
	return &c, nil
}

func (r *FlashcardRepository) GetReview(ctx context.Context, cardID, studentID uuid.UUID) (*domain.CardReview, error) {
	var rv domain.CardReview
	err := r.db.GetContext(ctx, &rv,
		`SELECT * FROM card_reviews WHERE card_id = $1 AND student_id = $2`, cardID, studentID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("FlashcardRepository.GetReview: %w", err)
	}
	return &rv, nil
}

func (r *FlashcardRepository) SaveReview(ctx context.Context, rv *domain.CardReview) error {
	_, err := r.db.NamedExecContext(ctx, `
		INSERT INTO card_reviews (card_id, student_id, ease, interval_days, reps, lapses, due_at, reviewed_at)
		VALUES (:card_id, :student_id, :ease, :interval_days, :reps, :lapses, :due_at, :reviewed_at)
		ON CONFLICT (card_id, student_id) DO UPDATE SET
		  ease = EXCLUDED.ease, interval_days = EXCLUDED.interval_days, reps = EXCLUDED.reps,
		  lapses = EXCLUDED.lapses, due_at = EXCLUDED.due_at, reviewed_at = EXCLUDED.reviewed_at`, rv)
	if err != nil {
		return fmt.Errorf("FlashcardRepository.SaveReview: %w", err)
	}
	return nil
}
