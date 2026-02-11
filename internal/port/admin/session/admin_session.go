package session

import (
	"context"
	"time"
)

type AdminSession struct {
	Subject  string
	IssuedAt time.Time
}

type AdminSessionStore interface {
	Set(ctx context.Context, sessionID string, data *AdminSession) error
	Get(ctx context.Context, sessionID string) (*AdminSession, error)
	Del(ctx context.Context, sessionID string) error
}
