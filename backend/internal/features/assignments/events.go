package assignments

import (
	"context"
	"log/slog"

	"github.com/google/uuid"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
)

// EventNotifier — уведомление о событии (модуль notifications): текст на языке
// получателя, в приложении и в Telegram.
type EventNotifier interface {
	Notify(ctx context.Context, userID uuid.UUID, kind string, params map[string]string) error
}

// XPAwarder — очки ученику за занятие (модуль ai): засчитывает день в серию.
type XPAwarder interface {
	AwardXP(ctx context.Context, studentID uuid.UUID, amount int, reason string) error
}

// WithXP начисляет ученику очки за работу, сданную в срок.
func (s *Service) WithXP(x XPAwarder) *Service {
	s.xp = x
	return s
}

// awardOnTime — очки за первую сдачу не позже срока. Ошибка не мешает сдаче.
func (s *Service) awardOnTime(ctx context.Context, a *domain.Assignment, sub *domain.Submission) {
	if s.xp == nil || (a.DueDate != nil && sub.SubmittedAt.After(*a.DueDate)) {
		return
	}
	if err := s.xp.AwardXP(ctx, sub.StudentID, domain.XPAssignmentOnTime, "homework"); err != nil {
		slog.WarnContext(ctx, "award xp failed", slog.String("reason", "homework"), slog.Any("err", err))
	}
}

// WithEvents включает уведомления о событиях заданий.
func (s *Service) WithEvents(n EventNotifier) *Service {
	s.events = n
	return s
}

// notify: недоставленное уведомление не отменяет действие, только в журнал.
func (s *Service) notify(ctx context.Context, userID uuid.UUID, kind string, params map[string]string) {
	if s.events == nil {
		return
	}
	if err := s.events.Notify(ctx, userID, kind, params); err != nil {
		slog.WarnContext(ctx, "notify failed", slog.String("kind", kind), slog.Any("err", err))
	}
}

// GroupChanges — сообщить группе по сокету, что её задания изменились:
// открытый у ученика список обновится сразу, без «потянуть вниз».
type GroupChanges interface {
	AssignmentsChanged(ctx context.Context, groupID uuid.UUID)
}

// WithChanges включает живое обновление списка заданий у группы.
func (s *Service) WithChanges(c GroupChanges) *Service {
	s.changes = c
	return s
}

func (s *Service) changed(ctx context.Context, groupID uuid.UUID) {
	if s.changes != nil {
		s.changes.AssignmentsChanged(ctx, groupID)
	}
}
