package realtime

import (
	"context"

	"github.com/google/uuid"
)

// Tickets — одноразовые билеты на соединение: браузер не даёт передать токен
// в заголовке WebSocket, а в адресе токен попал бы в логи. Билет берут
// обычным запросом с токеном, он живёт 30 секунд и срабатывает один раз.
type Tickets interface {
	Issue(ctx context.Context, userID uuid.UUID) (string, error)
	// Redeem — владелец билета; ok=false — билета нет, истёк или уже использован.
	Redeem(ctx context.Context, ticket string) (userID uuid.UUID, ok bool, err error)
}
