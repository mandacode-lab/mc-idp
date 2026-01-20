package repo

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type ProviderRepository interface {
	Create(ctx context.Context, p *provider.Provider) error
	CreateWithTx(ctx context.Context, tx Tx, p *provider.Provider) error
	FindByID(ctx context.Context, id provider.ProviderID) (*provider.Provider, error)
	Update(ctx context.Context, p *provider.Provider) error
	UpdateWithTx(ctx context.Context, tx Tx, p *provider.Provider) error
	Delete(ctx context.Context, id provider.ProviderID) error
	DeleteWithTx(ctx context.Context, tx Tx, id provider.ProviderID) error
	List(ctx context.Context) ([]*provider.Provider, error)
	FindByName(ctx context.Context, name provider.ProviderName) (*provider.Provider, error)
	FindByType(ctx context.Context, providerType provider.AuthProviderType) ([]*provider.Provider, error)
	FindEnabled(ctx context.Context) ([]*provider.Provider, error)
	FindByNameAndPoolID(ctx context.Context, name provider.ProviderName, poolID pool.PoolID) (*provider.Provider, error)
	FindByTypeAndPoolID(ctx context.Context, providerType provider.AuthProviderType, poolID pool.PoolID) ([]*provider.Provider, error)
}
