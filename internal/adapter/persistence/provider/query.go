package provider

import (
	"context"

	"github.com/mandacode-lab/mc-idp/ent"
	entprovider "github.com/mandacode-lab/mc-idp/ent/provider"
	"github.com/mandacode-lab/mc-idp/internal/domain/provider"
	"github.com/mandacode-lab/mc-idp/internal/port/repo"
)

// FindByID implements [repo.ProviderRepository].
func (r *providerRepository) FindByID(ctx context.Context, id provider.ProviderInternalID) (*provider.Provider, error) {
	p, err := r.client.Provider.Query().
		Where(entprovider.IDEQ(id.Int())).
		WithOidc(func(q *ent.OIDCProviderQuery) {
			q.WithProvider()
		}).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toDomain(p)
}

// FindByProviderID implements [repo.ProviderRepository].
func (r *providerRepository) FindByProviderID(ctx context.Context, providerID provider.ProviderID) (*provider.Provider, error) {
	p, err := r.client.Provider.Query().
		Where(entprovider.ProviderIDEQ(providerID.String())).
		WithOidc(func(q *ent.OIDCProviderQuery) {
			q.WithProvider()
		}).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toDomain(p)
}

// List implements [repo.ProviderRepository].
func (r *providerRepository) List(ctx context.Context, opts repo.ListOptions, filter *repo.ProviderRepositoryListFilter) ([]*provider.Provider, error) {
	query := r.client.Provider.Query().
		WithOidc(func(q *ent.OIDCProviderQuery) {
			q.WithProvider()
		})

	// Apply filters
	if filter != nil {
		if filter.ProviderType != nil {
			query = query.Where(entprovider.ProviderTypeEQ(*filter.ProviderType))
		}
		if filter.NameContains != nil {
			query = query.Where(entprovider.NameContains(*filter.NameContains))
		}
		if filter.Enabled != nil {
			query = query.Where(entprovider.EnabledEQ(*filter.Enabled))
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
	query = query.Order(ent.Asc(entprovider.FieldCreatedAt))

	providers, err := query.All(ctx)
	if err != nil {
		return nil, err
	}

	return toDomainList(providers)
}
