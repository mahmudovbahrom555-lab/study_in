package realtime

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"github.com/go-chi/chi/v5"

	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/domain"
	apimw "github.com/mahmudovbahrom555-lab/study_in/backend/internal/middleware"
	"github.com/mahmudovbahrom555-lab/study_in/backend/internal/pkg/response"
)

// pingEvery — пинг держит соединение живым через прокси и мобильные сети.
const pingEvery = 30 * time.Second

type Handler struct {
	hub     *Hub
	tickets Tickets
	// origins — сайты, с которых можно подключиться из браузера (хосты без
	// схемы). Мобильное приложение заголовок Origin не шлёт.
	origins []string
}

func NewHandler(hub *Hub, tickets Tickets, origins []string) *Handler {
	return &Handler{hub: hub, tickets: tickets, origins: origins}
}

// RegisterTicketRoute — POST /ws/ticket, внутри группы маршрутов с входом.
func (h *Handler) RegisterTicketRoute(r chi.Router) {
	r.Post("/ws/ticket", h.ticket)
}

func (h *Handler) ticket(w http.ResponseWriter, r *http.Request) {
	t, err := h.tickets.Issue(r.Context(), apimw.UserIDFromCtx(r.Context()))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.OK(w, map[string]string{"ticket": t})
}

// Connect — GET /ws?ticket=…: соединение до закрытия. Монтируется вне
// middleware тайм-аута (иначе обрыв раз в минуту).
func (h *Handler) Connect(w http.ResponseWriter, r *http.Request) {
	user, ok, err := h.tickets.Redeem(r.Context(), r.URL.Query().Get("ticket"))
	if err != nil {
		response.Error(w, err)
		return
	}
	if !ok {
		response.Error(w, domain.ErrUnauthorized)
		return
	}
	// Сроки сервера (WriteTimeout) остались бы на соединении после перехода
	// на WebSocket — снимаем.
	rc := http.NewResponseController(w)
	_ = rc.SetReadDeadline(time.Time{})  // не поддерживается — значит, срока и нет
	_ = rc.SetWriteDeadline(time.Time{}) // то же
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: h.origins})
	if err != nil {
		return // Accept уже ответил клиенту
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ctx = conn.CloseRead(ctx) // входящие не нужны; закрытие клиентом отменит ctx
	c := &client{user: user, send: make(chan []byte, sendBuffer), drop: cancel}
	h.hub.add(c)
	defer h.hub.remove(c)
	serve(ctx, conn, c)
}

func serve(ctx context.Context, conn *websocket.Conn, c *client) {
	ping := time.NewTicker(pingEvery)
	defer ping.Stop()
	for {
		select {
		case msg := <-c.send:
			if err := write(ctx, conn, msg); err != nil {
				return
			}
		case <-ping.C:
			pctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			err := conn.Ping(pctx)
			cancel()
			if err != nil {
				return
			}
		case <-ctx.Done(): // клиент закрыл или не успевал читать
			conn.Close(websocket.StatusNormalClosure, "")
			return
		}
	}
}

func write(ctx context.Context, conn *websocket.Conn, msg []byte) error {
	wctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := conn.Write(wctx, websocket.MessageText, msg); err != nil {
		slog.Debug("realtime: write", slog.Any("err", err))
		return err
	}
	return nil
}
