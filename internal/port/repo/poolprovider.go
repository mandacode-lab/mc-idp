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
	PoolID            pool.PoolInternalID
	ProviderID        provider.ProviderInternalID
	Enabled           bool
	AttributeMappings map[attr.AttributeID]*attr.Attribute
}

type PoolProviderRepositoryListFilter struct {
	PoolID     *pool.PoolInternalID
	ProviderID *provider.ProviderInternalID
	Enabled    *bool
}

type PoolProviderRepository interface {
	Create(ctx context.Context, pp *poolprovider.PoolProvider) error
	CreateTx(ctx context.Context, tx Tx, pp *poolprovider.PoolProvider) error
	Update(ctx context.Context, pp *poolprovider.PoolProvider) error
	UpdateTx(ctx context.Context, tx Tx, pp *poolprovider.PoolProvider) error
	Delete(ctx context.Context, poolID pool.PoolInternalID, providerID provider.ProviderInternalID) error
	DeleteTx(ctx context.Context, tx Tx, poolID pool.PoolInternalID, providerID provider.ProviderInternalID) error
	FindByPoolID(ctx context.Context, poolID pool.PoolInternalID, opts ListOptions, filter *PoolProviderRepositoryListFilter) ([]*poolprovider.PoolProvider, error)
	FindByPoolAndProvider(ctx context.Context, poolID pool.PoolInternalID, providerID provider.ProviderInternalID) (*poolprovider.PoolProvider, error)
	FindByPoolAndProviderWithAttr(ctx context.Context, poolID pool.PoolInternalID, providerID provider.ProviderInternalID) (*PoolProviderAttributeView, error)
}
