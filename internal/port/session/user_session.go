package session

import (
	"context"
	"time"

	"github.com/mandacode-lab/mc-idp/internal/domain/client"
	"github.com/mandacode-lab/mc-idp/internal/domain/pool"
	"github.com/mandacode-lab/mc-idp/internal/domain/provider"
	"github.com/mandacode-lab/mc-idp/internal/domain/user"
)

// UserSession represents a user (refresh token) session.
type UserSession struct {
	SessionID    string
	RefreshToken string
	Issuer       pool.Issuer
	Subject      user.Subject
	PoolID       pool.PoolID
	ProviderID   provider.ProviderID
	ClientID     client.ClientID
	Audience     []client.Audience
	IssuedAt     time.Time
}

// UserSessionStore defines the interface for storing and retrieving user (refresh token) sessions.
type UserSessionStore interface {
	// Set stores a user session with the session ID as key
	Set(ctx context.Context, sessionID string, data *UserSession) error

	// Get retrieves a user session by session ID
	Get(ctx context.Context, sessionID string) (*UserSession, error)

	// Delete removes a user session
	Del(ctx context.Context, sessionID string) error
}
