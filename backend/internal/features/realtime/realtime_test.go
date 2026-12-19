package realtime

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/google/uuid"
)

type fixedAudience map[uuid.UUID][]uuid.UUID

func (a fixedAudience) GroupAudience(_ context.Context, g uuid.UUID) ([]uuid.UUID, error) {
	return a[g], nil
}

// memTickets — одноразовые билеты в памяти.
type memTickets struct {
	mu sync.Mutex
	m  map[string]uuid.UUID
}

func (t *memTickets) Issue(_ context.Context, u uuid.UUID) (string, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	tk := uuid.NewString()
	t.m[tk] = u
	return tk, nil
}

func (t *memTickets) Redeem(_ context.Context, tk string) (uuid.UUID, bool, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	u, ok := t.m[tk]
	delete(t.m, tk)
	return u, ok, nil
}

func TestHub_DeliversOnlyToTheGroup(t *testing.T) {
	group, member, stranger := uuid.New(), uuid.New(), uuid.New()
	h := NewHub(fixedAudience{group: {member}})
	in := &client{user: member, send: make(chan []byte, 1), drop: func() {}}
	out := &client{user: stranger, send: make(chan []byte, 1), drop: func() {}}
	h.add(in)
	h.add(out)

	h.PublishGroup(context.Background(), group, Event{Type: "message.created"})
	if len(in.send) != 1 {
		t.Fatal("member got nothing")
	}
	if len(out.send) != 0 {
		t.Fatal("a stranger got a group event")
	}
}

func TestHub_SlowClientIsDropped(t *testing.T) {
	group, member := uuid.New(), uuid.New()
	h := NewHub(fixedAudience{group: {member}})
	dropped := false
	c := &client{user: member, send: make(chan []byte), drop: func() { dropped = true }} // никто не читает
	h.add(c)
	h.PublishGroup(context.Background(), group, Event{Type: "x"})
	if !dropped {
		t.Fatal("a client that doesn't read must be dropped, not block the hub")
	}
}

// Настоящее соединение: билет → событие группы доходит; билет одноразовый.
func TestConnect_TicketThenEvent(t *testing.T) {
	group, user := uuid.New(), uuid.New()
	hub := NewHub(fixedAudience{group: {user}})
	tickets := &memTickets{m: map[string]uuid.UUID{}}
	h := NewHandler(hub, tickets, []string{"*"})
	srv := httptest.NewServer(http.HandlerFunc(h.Connect))
	defer srv.Close()
	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tk, _ := tickets.Issue(ctx, user)
	conn, _, err := dial(ctx, wsURL+"?ticket="+tk)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()

	// Соединение регистрируется в хабе асинхронно — ждём, пока появится.
	for i := 0; i < 50; i++ {
		hub.mu.Lock()
		n := len(hub.clients[user])
		hub.mu.Unlock()
		if n > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	hub.PublishGroup(ctx, group, Event{Type: "message.created", GroupID: group.String()})
	_, raw, err := conn.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var e Event
	if err := json.Unmarshal(raw, &e); err != nil || e.Type != "message.created" {
		t.Fatalf("got %s, %v", raw, err)
	}

	if _, status, err := dial(ctx, wsURL+"?ticket="+tk); err == nil || status != http.StatusUnauthorized {
		t.Fatalf("reused ticket must be refused, got %d", status)
	}
	if _, status, err := dial(ctx, wsURL+"?ticket=nope"); err == nil || status != http.StatusUnauthorized {
		t.Fatalf("unknown ticket must be refused, got %d", status)
	}
}

// dial — подключение с HTTP-статусом ответа (тело ответа закрыто).
func dial(ctx context.Context, url string) (*websocket.Conn, int, error) {
	conn, resp, err := websocket.Dial(ctx, url, nil)
	status := 0
	if resp != nil {
		status = resp.StatusCode
		if resp.Body != nil {
			_ = resp.Body.Close()
		}
	}
	return conn, status, err
}
