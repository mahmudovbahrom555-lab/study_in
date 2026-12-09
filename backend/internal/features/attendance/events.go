package attendance

import (
	"context"
	"log/slog"

	"github.com/google/uuid"
)

// EventNotifier — уведомление о событии (модуль notifications): текст на языке
// получателя, в приложении и в Telegram.
type EventNotifier interface {
	Notify(ctx context.Context, userID uuid.UUID, kind string, params map[string]string) error
}

// WithEvents включает уведомления о событиях посещаемости.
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
