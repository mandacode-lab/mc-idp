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
	CreateWithTx(ctx context.Context, tx Tx, p *provider.Provider) error
	FindByID(ctx context.Context, id provider.ProviderID) (*provider.Provider, error)
	Update(ctx context.Context, p *provider.Provider) error
	UpdateWithTx(ctx context.Context, tx Tx, p *provider.Provider) error
	Delete(ctx context.Context, id provider.ProviderID) error
	DeleteWithTx(ctx context.Context, tx Tx, id provider.ProviderID) error
	List(ctx context.Context, opts ListOptions, filter *ProviderRepositoryListFilter) ([]*provider.Provider, error)
}
