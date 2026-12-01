// Package complaints — жалобы на посты, группы и пользователей. Каждая жалоба
// сразу уходит владельцам в Telegram вместе с самим контентом и кнопками:
// скрыть, убрать из поиска, заблокировать, отклонить. После autoHideAt жалоб
// от разных людей пост или открытая группа скрываются сами, до решения владельца.
package complaints

import (
	"context"
	"fmt"
	"strings"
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

const (
	// dailyLimit — сколько жалоб в сутки может отправить один человек.
	dailyLimit = 20
	// autoHideAt — после стольких жалоб от разных людей пост или открытая
	// группа скрываются сами (решение владельцев, 2026-12-01).
	autoHideAt = 3
)

// Details — что показать владельцам: заголовок, сам контент, ключ фото.
type Details struct {
	Title     string
	Text      string
	AvatarKey *string
	IsPublic  bool // у группы: видна ли в поиске
}

type Repository interface {
	// TargetDetails — цель жалобы; ok=false — такой цели нет (или уже скрыта).
	TargetDetails(ctx context.Context, targetType string, targetID uuid.UUID) (d *Details, ok bool, err error)
	// Create сохраняет жалобу; created=false — этот человек уже жаловался на это.
	Create(ctx context.Context, reporterID uuid.UUID, targetType string, targetID uuid.UUID, reason string) (created bool, err error)
	CountByTarget(ctx context.Context, targetType string, targetID uuid.UUID) (int, error)
	CountByReporterSince(ctx context.Context, reporterID uuid.UUID, since time.Time) (int, error)
	ReporterLabel(ctx context.Context, reporterID uuid.UUID) (string, error)

	SetPostHidden(ctx context.Context, postID uuid.UUID, hidden bool) error
	SetGroupPublic(ctx context.Context, groupID uuid.UUID, public bool) error
	SetGroupArchived(ctx context.Context, groupID uuid.UUID, archived bool) error
	// SetUserActive(false) блокирует вход и отзывает refresh-токены.
	SetUserActive(ctx context.Context, userID uuid.UUID, active bool) error
	// OwnerOf — автор поста или репетитор группы.
	OwnerOf(ctx context.Context, targetType string, targetID uuid.UUID) (uuid.UUID, bool, error)
	ResolveTarget(ctx context.Context, targetType string, targetID uuid.UUID) error
}

// AdminNotifier — сообщение владельцам с кнопками (Telegram-бот).
type AdminNotifier interface {
	NotifyAdmins(ctx context.Context, text string, keyboard any) error
}

// PhotoSigner подписывает временную ссылку на фото профиля.
type PhotoSigner interface {
	PresignedGetURL(ctx context.Context, objectKey, filename string) (string, error)
}

type Service struct {
	repo   Repository
	admin  AdminNotifier
	photos PhotoSigner
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// WithNotifier — куда слать жалобы владельцам (без него жалобы только в БД).
func (s *Service) WithNotifier(a AdminNotifier) *Service {
	s.admin = a
	return s
}

// WithPhotoSigner — ссылка на фото в жалобе на пользователя.
func (s *Service) WithPhotoSigner(p PhotoSigner) *Service {
	s.photos = p
	return s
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
	d, ok, err := s.repo.TargetDetails(ctx, req.TargetType, req.TargetID)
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

	total, err := s.repo.CountByTarget(ctx, req.TargetType, req.TargetID)
	if err != nil {
		return fmt.Errorf("complaints count: %w", err)
	}
	autoHidden, err := s.autoHide(ctx, req.TargetType, req.TargetID, d, total)
	if err != nil {
		return err
	}
	if s.admin == nil {
		return nil
	}

	who, _ := s.repo.ReporterLabel(ctx, reporterID)
	var b strings.Builder
	fmt.Fprintf(&b, "🚩 Жалоба: %s\nНа: %s «%s»\nОт: %s\nВсего жалоб на это: %d\n\n%s",
		reasonLabel, typeLabel, d.Title, who, total, d.Text)
	if d.AvatarKey != nil && s.photos != nil {
		if url, err := s.photos.PresignedGetURL(ctx, *d.AvatarKey, ""); err == nil {
			fmt.Fprintf(&b, "\nФото профиля (ссылка на час): %s", url)
		}
	}
	keyboard := actionsKeyboard(req.TargetType, req.TargetID, d.IsPublic)
	if autoHidden != "" {
		fmt.Fprintf(&b, "\n\n🔒 %s автоматически — %d жалоб(ы) от разных людей. Проверьте.", autoHidden, total)
		keyboard = undoKeyboard(req.TargetType, req.TargetID, autoHideAction(req.TargetType))
	}
	// Жалоба сохранена — сбой Telegram её не отменяет.
	_ = s.admin.NotifyAdmins(ctx, truncate(b.String(), 3800), keyboard)
	return nil
}

// autoHide скрывает пост или убирает открытую группу из поиска, когда на них
// пожаловались autoHideAt разных людей. Пользователя сам не блокирует —
// это решает владелец. Возвращает, что сделано ("" — ничего).
func (s *Service) autoHide(ctx context.Context, targetType string, id uuid.UUID, d *Details, total int) (string, error) {
	if total != autoHideAt {
		return "", nil
	}
	switch {
	case targetType == "post":
		if err := s.repo.SetPostHidden(ctx, id, true); err != nil {
			return "", fmt.Errorf("complaints auto-hide post: %w", err)
		}
		return "Пост скрыт", nil
	case targetType == "group" && d.IsPublic:
		if err := s.repo.SetGroupPublic(ctx, id, false); err != nil {
			return "", fmt.Errorf("complaints auto-hide group: %w", err)
		}
		return "Группа убрана из поиска", nil
	}
	return "", nil
}

func autoHideAction(targetType string) string {
	if targetType == "post" {
		return "hide"
	}
	return "unlist"
}

func truncate(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}
