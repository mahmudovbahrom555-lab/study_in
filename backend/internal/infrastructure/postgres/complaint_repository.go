package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type ComplaintRepository struct{ db *sqlx.DB }

func NewComplaintRepository(db *sqlx.DB) *ComplaintRepository { return &ComplaintRepository{db: db} }

// targetTitleQueries — заголовок цели жалобы для сообщения владельцам.
var targetTitleQueries = map[string]string{
	"post":  `SELECT LEFT(body, 120) FROM posts WHERE id = $1 AND deleted_at IS NULL`,
	"group": `SELECT name FROM groups WHERE id = $1 AND deleted_at IS NULL`,
	"user":  `SELECT name FROM users WHERE id = $1 AND deleted_at IS NULL`,
}

func (r *ComplaintRepository) TargetTitle(ctx context.Context, targetType string, targetID uuid.UUID) (string, bool, error) {
	q, ok := targetTitleQueries[targetType]
	if !ok {
		return "", false, nil
	}
	var title string
	err := r.db.GetContext(ctx, &title, q, targetID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("ComplaintRepository.TargetTitle: %w", err)
	}
	return title, true, nil
}

func (r *ComplaintRepository) Create(ctx context.Context, reporterID uuid.UUID, targetType string, targetID uuid.UUID, reason string) (bool, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO complaints (reporter_id, target_type, target_id, reason) VALUES ($1, $2, $3, $4)
		ON CONFLICT (reporter_id, target_type, target_id) DO NOTHING`,
		reporterID, targetType, targetID, reason)
	if err != nil {
		return false, fmt.Errorf("ComplaintRepository.Create: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("ComplaintRepository.Create rows: %w", err)
	}
	return n == 1, nil
}

func (r *ComplaintRepository) CountByTarget(ctx context.Context, targetType string, targetID uuid.UUID) (int, error) {
	var n int
	err := r.db.GetContext(ctx, &n,
		`SELECT COUNT(*) FROM complaints WHERE target_type = $1 AND target_id = $2`, targetType, targetID)
	if err != nil {
		return 0, fmt.Errorf("ComplaintRepository.CountByTarget: %w", err)
	}
	return n, nil
}

func (r *ComplaintRepository) CountByReporterSince(ctx context.Context, reporterID uuid.UUID, since time.Time) (int, error) {
	var n int
	err := r.db.GetContext(ctx, &n,
		`SELECT COUNT(*) FROM complaints WHERE reporter_id = $1 AND created_at >= $2`, reporterID, since)
	if err != nil {
		return 0, fmt.Errorf("ComplaintRepository.CountByReporterSince: %w", err)
	}
	return n, nil
}

// ReporterLabel — «Имя (роль)»: владельцам видно, кто пожаловался.
func (r *ComplaintRepository) ReporterLabel(ctx context.Context, reporterID uuid.UUID) (string, error) {
	var label string
	err := r.db.GetContext(ctx, &label,
		`SELECT name || ' (' || COALESCE(role, '—') || ')' FROM users WHERE id = $1`, reporterID)
	if err != nil {
		return "", fmt.Errorf("ComplaintRepository.ReporterLabel: %w", err)
	}
	return label, nil
}
