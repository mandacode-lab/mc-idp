package repo

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type ProviderRepositoryListFilter struct {
	ProviderType *provider.AuthProviderType
	NameContains *string
	Enabled      *bool
}

type ProviderRepository interface {
	Create(ctx context.Context, p *provider.Provider) error
	CreateTx(ctx context.Context, tx Tx, p *provider.Provider) error
	Update(ctx context.Context, p *provider.Provider) error
	UpdateTx(ctx context.Context, tx Tx, p *provider.Provider) error
	Delete(ctx context.Context, id provider.ProviderInternalID) error
	DeleteTx(ctx context.Context, tx Tx, id provider.ProviderInternalID) error
	List(ctx context.Context, opts ListOptions, filter *ProviderRepositoryListFilter) ([]*provider.Provider, error)
	FindByID(ctx context.Context, id provider.ProviderInternalID) (*provider.Provider, error)
	FindByProviderID(ctx context.Context, providerID provider.ProviderID) (*provider.Provider, error)
}
