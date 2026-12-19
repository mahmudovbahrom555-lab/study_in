// Package realtime — события в реальном времени через одно WebSocket-
// соединение на приложение (docs/design/CHAT.md, раздел 5;
// docs/design/LIVE-QUIZ.md). Писать — через REST, сокет только доставляет.
package realtime

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"

	"github.com/google/uuid"
)

// Event — то, что получает приложение.
type Event struct {
	Type    string `json:"type"`
	GroupID string `json:"group_id,omitempty"`
	Data    any    `json:"data,omitempty"`
}

// Audience — кому доставлять события группы: репетитор и ученики.
type Audience interface {
	GroupAudience(ctx context.Context, groupID uuid.UUID) ([]uuid.UUID, error)
}

// sendBuffer — сколько событий ждёт отправки одному клиенту. Переполнилось —
// клиент не успевает читать, его отключают: не тормозить остальных.
const sendBuffer = 32

type client struct {
	user uuid.UUID
	send chan []byte
	drop context.CancelFunc
}

// Hub держит подключения этого экземпляра сервера. Сервер сейчас один;
// когда их станет больше, PublishGroup пойдёт через Redis pub/sub.
type Hub struct {
	audience Audience
	mu       sync.Mutex
	clients  map[uuid.UUID]map[*client]struct{}
}

func NewHub(a Audience) *Hub {
	return &Hub{audience: a, clients: map[uuid.UUID]map[*client]struct{}{}}
}

func (h *Hub) add(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients[c.user] == nil {
		h.clients[c.user] = map[*client]struct{}{}
	}
	h.clients[c.user][c] = struct{}{}
}

func (h *Hub) remove(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients[c.user], c)
	if len(h.clients[c.user]) == 0 {
		delete(h.clients, c.user)
	}
}

// PublishGroup доставляет событие подключённым участникам группы. Состав
// группы берётся при каждой рассылке: вступил или вышел — события сразу
// правильные, без переподключения. Ошибки не возвращает: событие — подсказка
// приложению, данные оно всё равно берёт через REST.
func (h *Hub) PublishGroup(ctx context.Context, groupID uuid.UUID, e Event) {
	users, err := h.audience.GroupAudience(ctx, groupID)
	if err != nil {
		slog.WarnContext(ctx, "realtime: group audience", slog.Any("err", err))
		return
	}
	msg, err := json.Marshal(e)
	if err != nil {
		slog.WarnContext(ctx, "realtime: marshal event", slog.Any("err", err))
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, u := range users {
		h.deliver(h.clients[u], msg)
	}
}

// PublishUser доставляет событие одному пользователю (на все его устройства):
// например, своё место в живом тесте — только ему.
func (h *Hub) PublishUser(ctx context.Context, userID uuid.UUID, e Event) {
	msg, err := json.Marshal(e)
	if err != nil {
		slog.WarnContext(ctx, "realtime: marshal event", slog.Any("err", err))
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.deliver(h.clients[userID], msg)
}

// deliver — отправка без ожидания; не успевающий читать отключается.
func (h *Hub) deliver(to map[*client]struct{}, msg []byte) {
	for c := range to {
		select {
		case c.send <- msg:
		default:
			c.drop()
		}
	}
}
