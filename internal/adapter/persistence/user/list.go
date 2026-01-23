package user

import (
	"context"

	entuser "github.com/mandacode-com/mandacode-idp/ent/user"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// List lists users with pagination and filtering.
func (r *Repository) List(ctx context.Context, opts repo.ListOptions, filter *repo.UserRepositoryListFilter) ([]*user.User, error) {
	query := r.client.User.Query().
		WithAttributes()

	// Apply filters
	if filter != nil {
		if filter.SubjectContains != nil {
			query = query.Where(entuser.SubjectContains(*filter.SubjectContains))
		}
		if filter.PoolID != nil {
			query = query.Where(entuser.PoolID(string(*filter.PoolID)))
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
	query = query.Order(entuser.ByCreatedAt())

	entities, err := query.All(ctx)
	if err != nil {
		return nil, err
	}

	return toDomainList(entities), nil
}
