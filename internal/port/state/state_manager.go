package state

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type StateManager interface {
	Issue(ctx context.Context, providerID provider.ProviderID) (string, error)
	Consume(ctx context.Context, state string) (provider.ProviderID, error)
}
