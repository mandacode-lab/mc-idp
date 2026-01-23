package client

import (
	"context"

	entclient "github.com/mandacode-com/mandacode-idp/ent/appclient"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// List lists clients with pagination and filtering.
func (r *Repository) List(ctx context.Context, opts repo.ListOptions, filter *repo.ClientRepositoryListFilter) ([]*client.Client, error) {
	query := r.client.AppClient.Query()

	// Apply filters
	if filter != nil {
		if filter.PoolID != nil {
			query = query.Where(entclient.PoolID(string(*filter.PoolID)))
		}
		if filter.NameContains != nil {
			query = query.Where(entclient.NameContains(*filter.NameContains))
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
	query = query.Order(entclient.ByCreatedAt())

	entities, err := query.All(ctx)
	if err != nil {
		return nil, err
	}

	return toDomainList(entities), nil
}
