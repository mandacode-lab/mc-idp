package pool

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	entpool "github.com/mandacode-com/mandacode-idp/ent/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

// FindByID finds a pool by ID.
func (r *Repository) FindByID(ctx context.Context, id pool.PoolID) (*pool.Pool, error) {
	e, err := r.client.Pool.Query().
		Where(entpool.ID(id.String())).
		WithAttributes().
		Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toDomain(e), nil
}
