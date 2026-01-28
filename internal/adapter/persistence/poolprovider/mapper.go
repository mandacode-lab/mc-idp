package poolprovider

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/poolprovider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// toDomain converts an ent.PoolProvider to a domain poolprovider.PoolProvider
func toDomain(pp *ent.PoolProvider) *poolprovider.PoolProvider {
	if pp == nil {
		return nil
	}

	claimDefs := make(map[poolprovider.ClaimKey]*poolprovider.ClaimDefinition)
	if edges := pp.Edges.ClaimDefinitions; edges != nil {
		for _, cd := range edges {
			claimDefs[poolprovider.ClaimKey(cd.ClaimKey)] = claimDefToDomain(cd)
		}
	}

	return poolprovider.NewPoolProvider(
		newPoolInternalID(pp.PoolID),
		newProviderInternalID(pp.ProviderID),
		pp.Enabled,
		claimDefs,
		pp.CreatedAt,
		pp.UpdatedAt,
	)
}

// toDomainList converts a slice of ent.PoolProvider to a slice of domain poolprovider.PoolProvider
func toDomainList(pps []*ent.PoolProvider) []*poolprovider.PoolProvider {
	result := make([]*poolprovider.PoolProvider, len(pps))
	for i, pp := range pps {
		result[i] = toDomain(pp)
	}
	return result
}

// toFullDomain converts an ent.PoolProvider with edges to a FullPoolProvider
func toFullDomain(pp *ent.PoolProvider) *repo.FullPoolProvider {
	if pp == nil {
		return nil
	}

	return &repo.FullPoolProvider{
		PoolProvider: toDomain(pp),
		Pool:         poolToDomain(pp.Edges.Pool),
		Provider:     providerToDomain(pp.Edges.Provider),
	}
}

// toFullDomainList converts a slice of ent.PoolProvider with edges to a slice of FullPoolProvider
func toFullDomainList(pps []*ent.PoolProvider) []*repo.FullPoolProvider {
	result := make([]*repo.FullPoolProvider, len(pps))
	for i, pp := range pps {
		result[i] = toFullDomain(pp)
	}
	return result
}

// claimDefToDomain converts an ent.ClaimDefinition to a domain poolprovider.ClaimDefinition
func claimDefToDomain(cd *ent.ClaimDefinition) *poolprovider.ClaimDefinition {
	if cd == nil {
		return nil
	}

	return poolprovider.NewClaimDefinition(
		poolprovider.ClaimKey(cd.ClaimKey),
		cd.ClaimTarget,
		cd.ClaimFormat,
		cd.CreatedAt,
		cd.UpdatedAt,
	)
}

// poolToDomain converts an ent.Pool to a domain pool.Pool
func poolToDomain(p *ent.Pool) *pool.Pool {
	if p == nil {
		return nil
	}

	return pool.NewPool(
		newPoolInternalIDPtr(p.ID),
		pool.PoolID(p.PoolID),
		pool.PoolName(p.Name),
		pool.PoolDescription(p.Description),
		pool.Issuer(p.Issuer),
		p.CreatedAt,
		p.UpdatedAt,
	)
}

// providerToDomain converts an ent.Provider to a domain provider.Provider
func providerToDomain(p *ent.Provider) *provider.Provider {
	if p == nil {
		return nil
	}

	return provider.NewProvider(
		newProviderInternalIDPtr(p.ID),
		provider.ProviderID(p.ProviderID),
		provider.ProviderName(p.Name),
		p.ProviderType,
		p.Enabled,
		nil, // OIDC is not needed for pool provider queries
		p.CreatedAt,
		p.UpdatedAt,
	)
}

func newPoolInternalID(id int64) pool.PoolInternalID {
	return pool.PoolInternalID(id)
}

func newPoolInternalIDPtr(id int64) *pool.PoolInternalID {
	pid := pool.PoolInternalID(id)
	return &pid
}

func newProviderInternalID(id int64) provider.ProviderInternalID {
	return provider.ProviderInternalID(id)
}

func newProviderInternalIDPtr(id int64) *provider.ProviderInternalID {
	pid := provider.ProviderInternalID(id)
	return &pid
}
