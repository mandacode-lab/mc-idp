package session

import (
	"context"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

// RefreshSessionData represents a refresh token session.
type RefreshSessionData struct {
	Issuer     pool.Issuer
	Subject    user.Subject
	PoolID     pool.PoolID
	ProviderID provider.ProviderID
	ClientID   client.ClientID
	Audience   []domain.Audience
	Roles      []user.Role
	IssuedAt   time.Time
}

// RefreshTokenStore defines the interface for storing and retrieving refresh token sessions.
type RefreshTokenStore interface {
	// Set stores a refresh token session with the token as key
	Set(ctx context.Context, token string, data *RefreshSessionData) error

	// Get retrieves a refresh token session by token
	Get(ctx context.Context, token string) (*RefreshSessionData, error)

	// Delete removes a refresh token session
	Del(ctx context.Context, token string) error
}
