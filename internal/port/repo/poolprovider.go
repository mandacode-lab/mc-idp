package repo

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/poolprovider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type PoolProviderRepositoryListFilter struct {
	PoolID     *pool.PoolID
	ProviderID *provider.ProviderID
	Enabled    *bool
}

type FullPoolProvider struct {
	PoolProvider *poolprovider.PoolProvider
	Pool         *pool.Pool
	Provider     *provider.Provider
}

type PoolProviderRepository interface {
	Create(ctx context.Context, pp *poolprovider.PoolProvider) error
	CreateTx(ctx context.Context, tx Tx, pp *poolprovider.PoolProvider) error
	Update(ctx context.Context, pp *poolprovider.PoolProvider) error
	UpdateTx(ctx context.Context, tx Tx, pp *poolprovider.PoolProvider) error
	Delete(ctx context.Context, poolID pool.PoolID, providerID provider.ProviderID) error
	DeleteTx(ctx context.Context, tx Tx, poolID pool.PoolID, providerID provider.ProviderID) error
	List(ctx context.Context, opts ListOptions, filter *PoolProviderRepositoryListFilter) ([]*poolprovider.PoolProvider, error)
	FindByPoolID(ctx context.Context, poolID pool.PoolID) ([]*poolprovider.PoolProvider, error)
	FindByPoolAndProvider(ctx context.Context, poolID pool.PoolID, providerID provider.ProviderID) (*poolprovider.PoolProvider, error)
	FindFullByPoolID(ctx context.Context, poolID pool.PoolID) ([]*FullPoolProvider, error)
	FindFullByPoolAndProvider(ctx context.Context, poolID pool.PoolID, providerID provider.ProviderID) (*FullPoolProvider, error)
}
