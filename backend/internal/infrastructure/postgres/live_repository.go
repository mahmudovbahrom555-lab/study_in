package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

// LiveRepository — история живых тестов (live.Repository).
type LiveRepository struct{ db *sqlx.DB }

func NewLiveRepository(db *sqlx.DB) *LiveRepository { return &LiveRepository{db: db} }

func (r *LiveRepository) CreateSession(ctx context.Context, s *domain.LiveSession) error {
	_, err := r.db.NamedExecContext(ctx, `
		INSERT INTO live_sessions (id, group_id, quiz_id, teacher_id, question_seconds, show_ranking, started_at)
		VALUES (:id, :group_id, :quiz_id, :teacher_id, :question_seconds, :show_ranking, :started_at)`, s)
	if err != nil {
		return fmt.Errorf("LiveRepository.CreateSession: %w", err)
	}
	return nil
}

func (r *LiveRepository) SaveAnswer(ctx context.Context, sessionID, questionID, studentID uuid.UUID, a domain.LiveAnswer) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO live_answers (session_id, question_id, student_id, answer, is_correct, points, answered_ms)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		sessionID, questionID, studentID, a.Answer, a.IsCorrect, a.Points, a.AnsweredMs)
	if err != nil {
		return fmt.Errorf("LiveRepository.SaveAnswer: %w", err)
	}
	return nil
}

func (r *LiveRepository) EndSession(ctx context.Context, id uuid.UUID, at time.Time) error {
	if _, err := r.db.ExecContext(ctx, `UPDATE live_sessions SET ended_at = $2 WHERE id = $1`, id, at); err != nil {
		return fmt.Errorf("LiveRepository.EndSession: %w", err)
	}
	return nil
}

func (r *LiveRepository) MarkSaved(ctx context.Context, id uuid.UUID, at time.Time) error {
	if _, err := r.db.ExecContext(ctx, `UPDATE live_sessions SET saved_at = $2 WHERE id = $1`, id, at); err != nil {
		return fmt.Errorf("LiveRepository.MarkSaved: %w", err)
	}
	return nil
}
