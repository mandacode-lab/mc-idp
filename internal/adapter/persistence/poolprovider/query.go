package poolprovider

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	entpool "github.com/mandacode-com/mandacode-idp/ent/pool"
	entpp "github.com/mandacode-com/mandacode-idp/ent/poolprovider"
	entprovider "github.com/mandacode-com/mandacode-idp/ent/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/poolprovider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// FindByPoolID implements [repo.PoolProviderRepository].
func (r *poolProviderRepository) FindByPoolID(ctx context.Context, poolID pool.PoolID) ([]*poolprovider.PoolProvider, error) {
	pps, err := r.client.PoolProvider.Query().
		Where(entpp.HasPoolWith(entpool.PoolIDEQ(poolID.String()))).
		WithClaimDefinitions().
		All(ctx)
	if err != nil {
		return nil, err
	}

	return toDomainList(pps), nil
}

// FindByPoolAndProvider implements [repo.PoolProviderRepository].
func (r *poolProviderRepository) FindByPoolAndProvider(ctx context.Context, poolID pool.PoolID, providerID provider.ProviderID) (*poolprovider.PoolProvider, error) {
	pp, err := r.client.PoolProvider.Query().
		Where(
			entpp.HasPoolWith(entpool.PoolIDEQ(poolID.String())),
			entpp.HasProviderWith(entprovider.ProviderIDEQ(providerID.String())),
		).
		WithClaimDefinitions().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toDomain(pp), nil
}

// FindFullByPoolID implements [repo.PoolProviderRepository].
func (r *poolProviderRepository) FindFullByPoolID(ctx context.Context, poolID pool.PoolID) ([]*repo.FullPoolProvider, error) {
	pps, err := r.client.PoolProvider.Query().
		Where(entpp.HasPoolWith(entpool.PoolIDEQ(poolID.String()))).
		WithPool().
		WithProvider().
		WithClaimDefinitions().
		All(ctx)
	if err != nil {
		return nil, err
	}

	return toFullDomainList(pps), nil
}

// FindFullByPoolAndProvider implements [repo.PoolProviderRepository].
func (r *poolProviderRepository) FindFullByPoolAndProvider(ctx context.Context, poolID pool.PoolID, providerID provider.ProviderID) (*repo.FullPoolProvider, error) {
	pp, err := r.client.PoolProvider.Query().
		Where(
			entpp.HasPoolWith(entpool.PoolIDEQ(poolID.String())),
			entpp.HasProviderWith(entprovider.ProviderIDEQ(providerID.String())),
		).
		WithPool().
		WithProvider().
		WithClaimDefinitions().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toFullDomain(pp), nil
}

// List implements [repo.PoolProviderRepository].
func (r *poolProviderRepository) List(ctx context.Context, opts repo.ListOptions, filter *repo.PoolProviderRepositoryListFilter) ([]*poolprovider.PoolProvider, error) {
	query := r.client.PoolProvider.Query().
		WithClaimDefinitions()

	// Apply filters
	if filter != nil {
		if filter.PoolID != nil {
			query = query.Where(entpp.HasPoolWith(entpool.PoolIDEQ(filter.PoolID.String())))
		}
		if filter.ProviderID != nil {
			query = query.Where(entpp.HasProviderWith(entprovider.ProviderIDEQ(filter.ProviderID.String())))
		}
		if filter.Enabled != nil {
			query = query.Where(entpp.EnabledEQ(*filter.Enabled))
		}
	}

	// Apply pagination
	if opts.Limit > 0 {
		query = query.Limit(opts.Limit)
	}
	if opts.Offset > 0 {
		query = query.Offset(opts.Offset)
	}

	// Order by
	query = query.Order(ent.Asc(entpp.FieldCreatedAt))

	pps, err := query.All(ctx)
	if err != nil {
		return nil, err
	}

	return toDomainList(pps), nil
}
