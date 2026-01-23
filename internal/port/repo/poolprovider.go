package repo

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/poolprovider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

// PoolProviderAttributeView includes pool provider with its attribute definitions for validation
type PoolProviderAttributeView struct {
	PoolID            pool.PoolID
	ProviderID        provider.ProviderID
	Enabled           bool
	AttributeMappings map[attr.AttributeID]*attr.Attribute
}

type PoolProviderRepositoryListFilter struct {
	PoolID     *pool.PoolID
	ProviderID *provider.ProviderID
	Enabled    *bool
}

type PoolProviderRepository interface {
	Create(ctx context.Context, pp *poolprovider.PoolProvider) error
	CreateWithTx(ctx context.Context, tx Tx, pp *poolprovider.PoolProvider) error
	FindByPoolAndProvider(ctx context.Context, poolID pool.PoolID, providerID provider.ProviderID) (*poolprovider.PoolProvider, error)
	FindByPoolAndProviderWithAttr(ctx context.Context, poolID pool.PoolID, providerID provider.ProviderID) (*PoolProviderAttributeView, error)
	FindByPoolID(ctx context.Context, poolID pool.PoolID, opts ListOptions, filter *PoolProviderRepositoryListFilter) ([]*poolprovider.PoolProvider, error)
	Update(ctx context.Context, pp *poolprovider.PoolProvider) error
	UpdateWithTx(ctx context.Context, tx Tx, pp *poolprovider.PoolProvider) error
	Delete(ctx context.Context, poolID pool.PoolID, providerID provider.ProviderID) error
	DeleteWithTx(ctx context.Context, tx Tx, poolID pool.PoolID, providerID provider.ProviderID) error
}
