package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/features/complaints"
)

type ComplaintRepository struct{ db *sqlx.DB }

func NewComplaintRepository(db *sqlx.DB) *ComplaintRepository { return &ComplaintRepository{db: db} }

// TargetDetails — что показать владельцам в жалобе: заголовок и сам контент.
func (r *ComplaintRepository) TargetDetails(ctx context.Context, targetType string, id uuid.UUID) (*complaints.Details, bool, error) {
	var row struct {
		Title     string  `db:"title"`
		Text      string  `db:"text"`
		AvatarKey *string `db:"avatar_key"`
		IsPublic  bool    `db:"is_public"`
	}
	var q string
	switch targetType {
	case "post":
		q = `SELECT LEFT(p.body, 60) AS title,
		            'Текст поста:' || chr(10) || LEFT(p.body, 1500) || chr(10) || chr(10) ||
		            'Группа: ' || g.name || chr(10) || chr(10) ||
		            'Автор: ' || u.name || COALESCE(' @' || u.username, '') || chr(10) ||
		            'Телефон: ' || COALESCE(u.phone, '—') || chr(10) ||
		            COALESCE('Email: ' || u.email || chr(10), '') ||
		            CASE WHEN u.is_active THEN 'Аккаунт активен' ELSE 'Аккаунт заблокирован' END AS text,
		            u.avatar_url AS avatar_key, FALSE AS is_public
		     FROM posts p JOIN users u ON u.id = p.author_id JOIN groups g ON g.id = p.group_id
		     WHERE p.id = $1 AND p.deleted_at IS NULL`
	case "group":
		q = `SELECT g.name AS title,
		            'Группа: ' || g.name || chr(10) ||
		            COALESCE('Предмет: ' || g.subject || chr(10), '') ||
		            COALESCE('Описание: ' || LEFT(g.description, 800) || chr(10), '') ||
		            CASE WHEN g.is_public THEN 'Открытая (видна в поиске)' ELSE 'Закрытая' END ||
		            ', учеников: ' || (SELECT COUNT(*) FROM group_members m WHERE m.group_id = g.id) || chr(10) ||
		            'Карточка группы: https://mamu.education/#/join/' || g.invite_code || chr(10) || chr(10) ||
		            'Репетитор: ' || u.name || COALESCE(' @' || u.username, '') || chr(10) ||
		            'Телефон: ' || COALESCE(u.phone, '—') || chr(10) ||
		            COALESCE('Email: ' || u.email || chr(10), '') ||
		            CASE WHEN u.is_active THEN 'Аккаунт активен' ELSE 'Аккаунт заблокирован' END AS text,
		            u.avatar_url AS avatar_key, g.is_public
		     FROM groups g JOIN users u ON u.id = g.teacher_id
		     WHERE g.id = $1 AND g.deleted_at IS NULL`
	case "user":
		q = `SELECT u.name AS title,
		            'Имя: ' || u.name || chr(10) ||
		            'Роль: ' || COALESCE(u.role, '—') || chr(10) ||
		            COALESCE('Username: @' || u.username || chr(10), '') ||
		            COALESCE('Телефон: ' || u.phone || chr(10), '') ||
		            COALESCE('Email: ' || u.email || chr(10), '') ||
		            CASE WHEN u.is_active THEN 'Аккаунт активен' ELSE 'Аккаунт заблокирован' END AS text,
		            u.avatar_url AS avatar_key, FALSE AS is_public
		     FROM users u WHERE u.id = $1 AND u.deleted_at IS NULL`
	default:
		return nil, false, nil
	}
	err := r.db.GetContext(ctx, &row, q, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("ComplaintRepository.TargetDetails: %w", err)
	}
	return &complaints.Details{Title: row.Title, Text: row.Text, AvatarKey: row.AvatarKey, IsPublic: row.IsPublic}, true, nil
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
		`SELECT COUNT(*) FROM complaints WHERE target_type = $1 AND target_id = $2 AND status = 'open'`,
		targetType, targetID)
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

func (r *ComplaintRepository) exec(ctx context.Context, op, q string, args ...any) error {
	if _, err := r.db.ExecContext(ctx, q, args...); err != nil {
		return fmt.Errorf("ComplaintRepository.%s: %w", op, err)
	}
	return nil
}

// SetPostHidden скрывает пост так же, как удаление автором (deleted_at), —
// поэтому его можно вернуть.
func (r *ComplaintRepository) SetPostHidden(ctx context.Context, id uuid.UUID, hidden bool) error {
	return r.exec(ctx, "SetPostHidden",
		`UPDATE posts SET deleted_at = CASE WHEN $2 THEN NOW() END WHERE id = $1`, id, hidden)
}

func (r *ComplaintRepository) SetGroupPublic(ctx context.Context, id uuid.UUID, public bool) error {
	return r.exec(ctx, "SetGroupPublic",
		`UPDATE groups SET is_public = $2, updated_at = NOW() WHERE id = $1`, id, public)
}

func (r *ComplaintRepository) SetGroupArchived(ctx context.Context, id uuid.UUID, archived bool) error {
	return r.exec(ctx, "SetGroupArchived",
		`UPDATE groups SET is_archived = $2, updated_at = NOW() WHERE id = $1`, id, archived)
}

// SetUserActive(false): вход и обновление токена проверяют is_active, а
// отозванные refresh-токены выводят человека со всех устройств (доступ
// живёт не дольше access-токена, 15 минут).
func (r *ComplaintRepository) SetUserActive(ctx context.Context, id uuid.UUID, active bool) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("ComplaintRepository.SetUserActive begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }() // после Commit — no-op
	if _, err := tx.ExecContext(ctx,
		`UPDATE users SET is_active = $2, updated_at = NOW() WHERE id = $1`, id, active); err != nil {
		return fmt.Errorf("ComplaintRepository.SetUserActive: %w", err)
	}
	if !active {
		if _, err := tx.ExecContext(ctx,
			`UPDATE refresh_tokens SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`, id); err != nil {
			return fmt.Errorf("ComplaintRepository.SetUserActive revoke: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("ComplaintRepository.SetUserActive commit: %w", err)
	}
	return nil
}

func (r *ComplaintRepository) ResolveTarget(ctx context.Context, targetType string, id uuid.UUID) error {
	return r.exec(ctx, "ResolveTarget",
		`UPDATE complaints SET status = 'resolved' WHERE target_type = $1 AND target_id = $2 AND status = 'open'`,
		targetType, id)
}

// OwnerOf — кто отвечает за цель жалобы: автор поста или репетитор группы.
func (r *ComplaintRepository) OwnerOf(ctx context.Context, targetType string, id uuid.UUID) (uuid.UUID, bool, error) {
	var q string
	switch targetType {
	case "post":
		q = `SELECT author_id FROM posts WHERE id = $1`
	case "group":
		q = `SELECT teacher_id FROM groups WHERE id = $1`
	default:
		return uuid.Nil, false, nil
	}
	var owner uuid.UUID
	err := r.db.GetContext(ctx, &owner, q, id)
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, false, nil
	}
	if err != nil {
		return uuid.Nil, false, fmt.Errorf("ComplaintRepository.OwnerOf: %w", err)
	}
	return owner, true, nil
}
