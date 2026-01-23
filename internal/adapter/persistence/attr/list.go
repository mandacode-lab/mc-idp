package attr

import (
	"context"

	entattr "github.com/mandacode-com/mandacode-idp/ent/attribute"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// List lists attributes with pagination and filtering.
func (r *Repository) List(ctx context.Context, opts repo.ListOptions, filter *repo.AttributeRepositoryListFilter) ([]*attr.Attribute, error) {
	query := r.client.Attribute.Query()

	// Apply filters
	if filter != nil {
		if filter.System != nil {
			query = query.Where(entattr.System(*filter.System))
		}
		if filter.NameContains != nil {
			query = query.Where(entattr.NameContains(*filter.NameContains))
		}
		if filter.DataType != nil {
			query = query.Where(entattr.DataTypeEQ(*filter.DataType))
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
	query = query.Order(entattr.ByCreatedAt())

	entities, err := query.All(ctx)
	if err != nil {
		return nil, err
	}

	return toDomainList(entities), nil
}
