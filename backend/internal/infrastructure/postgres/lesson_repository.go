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
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/lessons"
)

type LessonRepository struct{ db *sqlx.DB }

func NewLessonRepository(db *sqlx.DB) *LessonRepository { return &LessonRepository{db: db} }

func (r *LessonRepository) DueLessons(ctx context.Context, weekday int, from, to string) ([]lessons.DueLesson, error) {
	var out []lessons.DueLesson
	err := r.db.SelectContext(ctx, &out, `
		SELECT gs.group_id, g.name AS group_name, to_char(gs.start_time, 'HH24:MI') AS start_time
		FROM group_schedule gs
		JOIN groups g ON g.id = gs.group_id AND g.deleted_at IS NULL AND NOT g.is_archived
		WHERE gs.weekday = $1 AND gs.start_time >= $2::time AND gs.start_time < $3::time`,
		weekday, from, to)
	if err != nil {
		return nil, fmt.Errorf("LessonRepository.DueLessons: %w", err)
	}
	return out, nil
}

func (r *LessonRepository) ClaimReminder(ctx context.Context, groupID uuid.UUID, date time.Time, start string) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO lesson_reminders (group_id, lesson_date, start_time) VALUES ($1, $2, $3::time)
		ON CONFLICT DO NOTHING`, groupID, date, start)
	if err != nil {
		return false, fmt.Errorf("LessonRepository.ClaimReminder: %w", err)
	}
	n, _ := res.RowsAffected()
	return n == 1, nil
}

func (r *LessonRepository) StudentIDs(ctx context.Context, groupID uuid.UUID) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	if err := r.db.SelectContext(ctx, &ids, `
		SELECT gm.student_id FROM group_members gm
		JOIN users u ON u.id = gm.student_id AND u.deleted_at IS NULL AND u.is_active
		WHERE gm.group_id = $1`, groupID); err != nil {
		return nil, fmt.Errorf("LessonRepository.StudentIDs: %w", err)
	}
	return ids, nil
}

func (r *LessonRepository) ClaimNotice(ctx context.Context, groupID, studentID uuid.UUID, date time.Time, kind string) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO lesson_notices (group_id, student_id, lesson_date, kind) VALUES ($1, $2, $3, $4)
		ON CONFLICT DO NOTHING`, groupID, studentID, date, kind)
	if err != nil {
		return false, fmt.Errorf("LessonRepository.ClaimNotice: %w", err)
	}
	n, _ := res.RowsAffected()
	return n == 1, nil
}

func (r *LessonRepository) MemberGroup(ctx context.Context, groupID, studentID uuid.UUID) (*domain.Group, error) {
	var g domain.Group
	err := r.db.GetContext(ctx, &g, `
		SELECT g.* FROM groups g
		JOIN group_members gm ON gm.group_id = g.id AND gm.student_id = $2
		WHERE g.id = $1 AND g.deleted_at IS NULL`, groupID, studentID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("LessonRepository.MemberGroup: %w", err)
	}
	return &g, nil
}

func (r *LessonRepository) UserName(ctx context.Context, id uuid.UUID) (string, error) {
	var name string
	if err := r.db.GetContext(ctx, &name, `SELECT name FROM users WHERE id = $1`, id); err != nil {
		return "", fmt.Errorf("LessonRepository.UserName: %w", err)
	}
	return name, nil
}
