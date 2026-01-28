package session

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type AuthTransaction struct {
	PoolID       pool.PoolID
	ProviderID   provider.ProviderID
	ClientID     client.ClientID
	RedirectURI  provider.RedirectURI
	State        string
	Nonce        string
	CodeVerifier *string
}

type AuthTransactionStore interface {
	Save(ctx context.Context, tx *AuthTransaction) error
	Get(ctx context.Context, state string) (*AuthTransaction, error)
	Delete(ctx context.Context, state string) error
}
