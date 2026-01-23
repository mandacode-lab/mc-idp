package session

import (
	"context"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

// RefreshTokenSession represents a refresh token session.
type RefreshTokenSession struct {
	Token      string
	Subject    user.Subject
	ClientID   client.ClientID
	PoolID     pool.PoolID
	ProviderID provider.ProviderID
	IssuedAt   time.Time
	ExpiresAt  time.Time
	RevokedAt  *time.Time
}

// RefreshTokenStore defines the interface for storing and retrieving refresh token sessions.
type RefreshTokenStore interface {
	// Save saves a refresh token session.
	Save(ctx context.Context, session *RefreshTokenSession) error

	// Find finds a refresh token session by token.
	Find(ctx context.Context, token string) (*RefreshTokenSession, error)

	// Revoke revokes a refresh token session by token.
	Revoke(ctx context.Context, token string) error

	// Delete deletes a refresh token session by token.
	Delete(ctx context.Context, token string) error
}
