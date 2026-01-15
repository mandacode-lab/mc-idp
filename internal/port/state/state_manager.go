package state

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider/oidc"
)

type OIDCLoginTransaction struct {
	OIDCClientID oidc.ClientID
	RedirectURI  oidc.RedirectURI
}

type LoginTransaction struct {
	ProviderID provider.ProviderID
	PoolID     pool.PoolID
	ClientID   client.ClientID
	OIDC       *OIDCLoginTransaction
}

type StateManager interface {
	// Issue(ctx context.Context, providerID provider.ProviderID) (string, error)
	// Consume(ctx context.Context, state string) (provider.ProviderID, error)
	Issue(ctx context.Context, tx *LoginTransaction) (string, error)
	Consume(ctx context.Context, state string) (*LoginTransaction, error)
}
