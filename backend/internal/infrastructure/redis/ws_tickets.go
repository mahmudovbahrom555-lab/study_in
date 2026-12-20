package redis

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// ticketTTL — сколько живёт билет на WebSocket: приложение подключается сразу.
const ticketTTL = 30 * time.Second

// WSTickets — одноразовые билеты на соединение (realtime.Tickets).
type WSTickets struct {
	client *redis.Client
}

func NewWSTickets(client *redis.Client) *WSTickets {
	return &WSTickets{client: client}
}

func ticketKey(t string) string { return "ws:ticket:" + t }

func (t *WSTickets) Issue(ctx context.Context, userID uuid.UUID) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("ws ticket: %w", err)
	}
	ticket := hex.EncodeToString(b)
	if err := t.client.Set(ctx, ticketKey(ticket), userID.String(), ticketTTL).Err(); err != nil {
		return "", fmt.Errorf("ws ticket: %w", err)
	}
	return ticket, nil
}

// Redeem забирает билет (GETDEL — второй раз им не войти).
func (t *WSTickets) Redeem(ctx context.Context, ticket string) (uuid.UUID, bool, error) {
	if ticket == "" {
		return uuid.Nil, false, nil
	}
	v, err := t.client.GetDel(ctx, ticketKey(ticket)).Result()
	if errors.Is(err, redis.Nil) {
		return uuid.Nil, false, nil
	}
	if err != nil {
		return uuid.Nil, false, fmt.Errorf("ws ticket: %w", err)
	}
	id, err := uuid.Parse(v)
	if err != nil {
		return uuid.Nil, false, nil
	}
	return id, true, nil
}
