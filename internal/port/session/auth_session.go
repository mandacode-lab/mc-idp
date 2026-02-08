package session

import (
	"context"

	"github.com/mandacode-lab/mc-idp/internal/domain/client"
	"github.com/mandacode-lab/mc-idp/internal/domain/pool"
	"github.com/mandacode-lab/mc-idp/internal/domain/provider"
)

type AuthSession struct {
	PoolID       pool.PoolID
	ProviderID   provider.ProviderID
	ClientID     client.ClientID
	RedirectURI  provider.RedirectURI
	State        string
	Nonce        string
	CodeVerifier *string
}

type AuthSessionStore interface {
	Save(ctx context.Context, tx *AuthSession) error
	Get(ctx context.Context, state string) (*AuthSession, error)
	Delete(ctx context.Context, state string) error
}
