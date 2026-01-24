package provider

import (
	"context"

	entprovider "github.com/mandacode-com/mandacode-idp/ent/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// List lists providers with pagination and filtering.
func (r *Repository) List(ctx context.Context, opts repo.ListOptions, filter *repo.ProviderRepositoryListFilter) ([]*provider.Provider, error) {
	query := r.client.Provider.Query().
		WithOidc()

	// Apply filters
	if filter != nil {
		if filter.ProviderType != nil {
			query = query.Where(entprovider.ProviderTypeEQ(*filter.ProviderType))
		}
		if filter.NameContains != nil {
			query = query.Where(entprovider.NameContains(*filter.NameContains))
		}
		if filter.Enabled != nil {
			query = query.Where(entprovider.Enabled(*filter.Enabled))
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
	query = query.Order(entprovider.ByCreatedAt())

	entities, err := query.All(ctx)
	if err != nil {
		return nil, err
	}

	return toDomainList(entities), nil
}
