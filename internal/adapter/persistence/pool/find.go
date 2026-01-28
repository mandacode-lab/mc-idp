package pool

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	entpool "github.com/mandacode-com/mandacode-idp/ent/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

// FindByID implements [repo.PoolRepository].
func (r *PoolRepository) FindByID(ctx context.Context, id pool.PoolInternalID) (*pool.Pool, error) {
	p, err := r.client.Pool.Query().
		Where(entpool.IDEQ(id.Int64())).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toDomain(p), nil
}

// FindByPoolID implements [repo.PoolRepository].
func (r *PoolRepository) FindByPoolID(ctx context.Context, poolID pool.PoolID) (*pool.Pool, error) {
	p, err := r.client.Pool.Query().
		Where(entpool.PoolIDEQ(poolID.String())).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toDomain(p), nil
}
