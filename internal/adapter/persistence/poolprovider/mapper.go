package poolprovider

import (
	"fmt"

	"github.com/mandacode-lab/mc-idp/ent"
	"github.com/mandacode-lab/mc-idp/internal/domain/pool"
	"github.com/mandacode-lab/mc-idp/internal/domain/poolprovider"
	"github.com/mandacode-lab/mc-idp/internal/domain/provider"
	repo "github.com/mandacode-lab/mc-idp/internal/port/repo"
)

// toDomain converts an ent.PoolProvider to a domain poolprovider.PoolProvider
func toDomain(pp *ent.PoolProvider) (*poolprovider.PoolProvider, error) {
	if pp == nil {
		return nil, fmt.Errorf("pool provider entity is nil")
	}

	poolID, err := pool.NewPoolInternalID(pp.PoolID)
	if err != nil {
		return nil, fmt.Errorf("invalid pool id: %w", err)
	}

	providerID, err := provider.NewProviderInternalID(pp.ProviderID)
	if err != nil {
		return nil, fmt.Errorf("invalid provider id: %w", err)
	}

	claimDefs := make(map[poolprovider.ClaimKey]*poolprovider.ClaimDefinition)
	if edges := pp.Edges.ClaimDefinitions; edges != nil {
		for _, cd := range edges {
			claimKey, err := poolprovider.NewClaimKey(cd.ClaimKey)
			if err != nil {
				return nil, fmt.Errorf("invalid claim key: %w", err)
			}
			claimDefs[claimKey] = claimDefToDomain(cd)
		}
	}

	return poolprovider.NewPoolProvider(
		poolID,
		providerID,
		pp.Enabled,
		claimDefs,
		pp.CreatedAt,
		pp.UpdatedAt,
	), nil
}

// toDomainList converts a slice of ent.PoolProvider to a slice of domain poolprovider.PoolProvider
func toDomainList(pps []*ent.PoolProvider) ([]*poolprovider.PoolProvider, error) {
	result := make([]*poolprovider.PoolProvider, 0, len(pps))
	for _, pp := range pps {
		domain, err := toDomain(pp)
		if err != nil {
			return nil, err
		}
		result = append(result, domain)
	}
	return result, nil
}

// toFullDomain converts an ent.PoolProvider with edges to a FullPoolProvider
func toFullDomain(pp *ent.PoolProvider) (*repo.FullPoolProvider, error) {
	if pp == nil {
		return nil, fmt.Errorf("pool provider entity is nil")
	}

	domainPP, err := toDomain(pp)
	if err != nil {
		return nil, err
	}

	var poolDomain *pool.Pool
	if pp.Edges.Pool != nil {
		poolDomain, err = poolToDomain(pp.Edges.Pool)
		if err != nil {
			return nil, fmt.Errorf("invalid pool: %w", err)
		}
	}

	var providerDomain *provider.Provider
	if pp.Edges.Provider != nil {
		providerDomain, err = providerToDomain(pp.Edges.Provider)
		if err != nil {
			return nil, fmt.Errorf("invalid provider: %w", err)
		}
	}

	return &repo.FullPoolProvider{
		PoolProvider: domainPP,
		Pool:         poolDomain,
		Provider:     providerDomain,
	}, nil
}

// toFullDomainList converts a slice of ent.PoolProvider with edges to a slice of FullPoolProvider
func toFullDomainList(pps []*ent.PoolProvider) ([]*repo.FullPoolProvider, error) {
	result := make([]*repo.FullPoolProvider, 0, len(pps))
	for _, pp := range pps {
		full, err := toFullDomain(pp)
		if err != nil {
			return nil, err
		}
		result = append(result, full)
	}
	return result, nil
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
func poolToDomain(p *ent.Pool) (*pool.Pool, error) {
	if p == nil {
		return nil, fmt.Errorf("pool entity is nil")
	}

	internalID, err := pool.NewPoolInternalID(p.ID)
	if err != nil {
		return nil, fmt.Errorf("invalid pool id: %w", err)
	}

	poolID, err := pool.NewPoolID(p.PoolID)
	if err != nil {
		return nil, fmt.Errorf("invalid pool_id: %w", err)
	}

	name, err := pool.NewPoolName(p.Name)
	if err != nil {
		return nil, fmt.Errorf("invalid pool name: %w", err)
	}

	var description pool.PoolDescription
	if p.Description != "" {
		description, err = pool.NewPoolDescription(p.Description)
		if err != nil {
			return nil, fmt.Errorf("invalid pool description: %w", err)
		}
	}

	var issuer pool.Issuer
	if p.Issuer != "" {
		issuer, err = pool.NewIssuer(p.Issuer)
		if err != nil {
			return nil, fmt.Errorf("invalid pool issuer: %w", err)
		}
	}

	return pool.NewPool(
		&internalID,
		poolID,
		name,
		description,
		issuer,
		p.CreatedAt,
		p.UpdatedAt,
	), nil
}

// providerToDomain converts an ent.Provider to a domain provider.Provider
func providerToDomain(p *ent.Provider) (*provider.Provider, error) {
	if p == nil {
		return nil, fmt.Errorf("provider entity is nil")
	}

	var id *provider.ProviderInternalID
	if p.ID > 0 {
		providerInternalID, err := provider.NewProviderInternalID(p.ID)
		if err != nil {
			return nil, fmt.Errorf("invalid provider id: %w", err)
		}
		id = &providerInternalID
	}

	providerID, err := provider.NewProviderID(p.ProviderID)
	if err != nil {
		return nil, fmt.Errorf("invalid provider_id: %w", err)
	}

	name, err := provider.NewProviderName(p.Name)
	if err != nil {
		return nil, fmt.Errorf("invalid provider name: %w", err)
	}

	return provider.NewProvider(
		id,
		providerID,
		name,
		p.ProviderType,
		p.Enabled,
		nil, // OIDC is not needed for pool provider queries
		p.CreatedAt,
		p.UpdatedAt,
	), nil
}
