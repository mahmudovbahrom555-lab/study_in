// Package complaints — жалобы на посты, группы и пользователей. Каждая жалоба
// сразу уходит владельцам в Telegram; решают они вручную (модерация v1).
package complaints

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

// Что можно обжаловать и по каким причинам — те же списки, что в CHECK БД.
var (
	targetTypes = map[string]string{"post": "пост в ленте", "group": "группа", "user": "пользователь"}
	reasons     = map[string]string{
		"spam":   "спам или реклама",
		"abuse":  "оскорбления, травля",
		"adult":  "непристойный контент",
		"danger": "опасно для ребёнка",
		"other":  "другое",
	}
)

// dailyLimit — сколько жалоб в сутки может отправить один человек.
const dailyLimit = 20

// Target — что обжалуют: заголовок для владельцев (текст поста, название
// группы, имя) и число жалоб на это же.
type Target struct {
	Title string
	Count int
}

type Repository interface {
	// TargetTitle — заголовок цели; ok=false — такой цели нет.
	TargetTitle(ctx context.Context, targetType string, targetID uuid.UUID) (title string, ok bool, err error)
	// Create сохраняет жалобу; created=false — этот человек уже жаловался на это.
	Create(ctx context.Context, reporterID uuid.UUID, targetType string, targetID uuid.UUID, reason string) (created bool, err error)
	CountByTarget(ctx context.Context, targetType string, targetID uuid.UUID) (int, error)
	CountByReporterSince(ctx context.Context, reporterID uuid.UUID, since time.Time) (int, error)
	ReporterLabel(ctx context.Context, reporterID uuid.UUID) (string, error)
}

// AdminNotifier — сообщение владельцам (Telegram-бот).
type AdminNotifier interface {
	NotifyAdmins(ctx context.Context, text string) error
}

type Service struct {
	repo  Repository
	admin AdminNotifier
}

func NewService(repo Repository, admin AdminNotifier) *Service {
	return &Service{repo: repo, admin: admin}
}

type CreateRequest struct {
	TargetType string    `json:"target_type" validate:"required"`
	TargetID   uuid.UUID `json:"target_id"   validate:"required"`
	Reason     string    `json:"reason"      validate:"required"`
}

var (
	errBadTarget = domain.NewError("BAD_COMPLAINT", "unknown target type or reason", domain.ErrValidation)
	errTooMany   = domain.NewError("TOO_MANY_COMPLAINTS", "too many complaints today", domain.ErrRateLimit)
)

// Create принимает жалобу и сообщает владельцам. Повторная жалоба того же
// человека на то же — успех без второго сообщения.
func (s *Service) Create(ctx context.Context, reporterID uuid.UUID, req CreateRequest) error {
	typeLabel, okType := targetTypes[req.TargetType]
	reasonLabel, okReason := reasons[req.Reason]
	if !okType || !okReason {
		return errBadTarget
	}
	title, ok, err := s.repo.TargetTitle(ctx, req.TargetType, req.TargetID)
	if err != nil {
		return fmt.Errorf("complaints target: %w", err)
	}
	if !ok {
		return domain.ErrNotFound
	}
	n, err := s.repo.CountByReporterSince(ctx, reporterID, time.Now().Add(-24*time.Hour))
	if err != nil {
		return fmt.Errorf("complaints rate: %w", err)
	}
	if n >= dailyLimit {
		return errTooMany
	}
	created, err := s.repo.Create(ctx, reporterID, req.TargetType, req.TargetID, req.Reason)
	if err != nil || !created {
		return err
	}
	if s.admin == nil {
		return nil
	}
	total, _ := s.repo.CountByTarget(ctx, req.TargetType, req.TargetID)
	who, _ := s.repo.ReporterLabel(ctx, reporterID)
	text := fmt.Sprintf("🚩 Жалоба: %s\nНа: %s «%s»\nID: %s\nОт: %s\nВсего жалоб на это: %d",
		reasonLabel, typeLabel, title, req.TargetID, who, total)
	// Жалоба сохранена — сбой Telegram её не отменяет.
	_ = s.admin.NotifyAdmins(ctx, text)
	return nil
}
