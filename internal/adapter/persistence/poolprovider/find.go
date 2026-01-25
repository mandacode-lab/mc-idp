package poolprovider

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	entpp "github.com/mandacode-com/mandacode-idp/ent/poolprovider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/poolprovider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// FindByPoolAndProvider finds a pool provider by pool ID and provider ID.
func (r *Repository) FindByPoolAndProvider(ctx context.Context, poolID pool.PoolInternalID, providerID provider.ProviderInternalID) (*poolprovider.PoolProvider, error) {
	e, err := r.client.PoolProvider.Query().
		Where(
			entpp.PoolID(poolID.String()),
			entpp.ProviderID(providerID.String()),
		).
		WithAttributeMappings().
		Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toDomain(e), nil
}

// FindByPoolAndProviderWithAttr finds a pool provider with attribute definitions.
func (r *Repository) FindByPoolAndProviderWithAttr(ctx context.Context, poolID pool.PoolInternalID, providerID provider.ProviderInternalID) (*repo.PoolProviderAttributeView, error) {
	e, err := r.client.PoolProvider.Query().
		Where(
			entpp.PoolID(poolID.String()),
			entpp.ProviderID(providerID.String()),
		).
		WithAttributeMappings(func(q *ent.PoolProviderAttrMappingQuery) {
			q.WithAttribute()
		}).
		Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toAttributeView(e), nil
}

// FindByPoolID finds pool providers by pool ID with pagination and filtering.
func (r *Repository) FindByPoolID(ctx context.Context, poolID pool.PoolInternalID, opts repo.ListOptions, filter *repo.PoolProviderRepositoryListFilter) ([]*poolprovider.PoolProvider, error) {
	query := r.client.PoolProvider.Query().
		Where(entpp.PoolID(poolID.String())).
		WithAttributeMappings()

	// Apply filters
	if filter != nil {
		if filter.ProviderID != nil {
			query = query.Where(entpp.ProviderID((*filter.ProviderID).String()))
		}
		if filter.Enabled != nil {
			query = query.Where(entpp.Enabled(*filter.Enabled))
		}
	}

	// Apply pagination
	if opts.Limit > 0 {
		query = query.Limit(opts.Limit)
	}
	if opts.Offset > 0 {
		query = query.Offset(opts.Offset)
	}

	// Order by created_at desc
	query = query.Order(entpp.ByCreatedAt())

	entities, err := query.All(ctx)
	if err != nil {
		return nil, err
	}

	return toDomainList(entities), nil
}
