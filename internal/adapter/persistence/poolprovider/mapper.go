package poolprovider

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/poolprovider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

// toDomain converts an ent.PoolProvider to a domain poolprovider.PoolProvider.
func toDomain(e *ent.PoolProvider) *poolprovider.PoolProvider {
	if e == nil {
		return nil
	}

	return poolprovider.NewPoolProvider(
		pool.PoolInternalID(e.PoolID),
		provider.ProviderInternalID(e.ProviderID),
		e.Enabled,
		e.CreatedAt,
		e.UpdatedAt,
	)
}

// toDomainList converts a slice of ent.PoolProvider to domain pool providers.
func toDomainList(entities []*ent.PoolProvider) []*poolprovider.PoolProvider {
	result := make([]*poolprovider.PoolProvider, len(entities))
	for i, e := range entities {
		result[i] = toDomain(e)
	}
	return result
}
