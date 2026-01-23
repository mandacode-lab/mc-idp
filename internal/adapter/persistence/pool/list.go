package pool

import (
	"context"

	entpool "github.com/mandacode-com/mandacode-idp/ent/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// List lists pools with pagination and filtering.
func (r *Repository) List(ctx context.Context, opts repo.ListOptions, filter *repo.PoolRepositoryListFilter) ([]*pool.Pool, error) {
	query := r.client.Pool.Query().
		WithAttributes()

	// Apply filters
	if filter != nil {
		if filter.NameContains != nil {
			query = query.Where(entpool.NameContains(*filter.NameContains))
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
	query = query.Order(entpool.ByCreatedAt())

	entities, err := query.All(ctx)
	if err != nil {
		return nil, err
	}

	return toDomainList(entities), nil
}
