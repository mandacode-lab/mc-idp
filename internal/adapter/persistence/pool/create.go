package pool

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Create implements [repo.PoolRepository].
func (r *poolRepository) Create(ctx context.Context, p *pool.Pool) (*pool.Pool, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, err
	}

	created, err := r.create(ctx, tx, p)
	if err != nil {
		_ = tx.Rollback()
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return toDomain(created), nil
}

// CreateTx implements [repo.PoolRepository].
func (r *poolRepository) CreateTx(ctx context.Context, repoTx repo.Tx, p *pool.Pool) (*pool.Pool, error) {
	entTx := tx.ExtractEntTx(repoTx)
	if entTx == nil {
		return r.Create(ctx, p)
	}

	created, err := r.create(ctx, entTx, p)
	if err != nil {
		return nil, err
	}

	return toDomain(created), nil
}

// create handles the actual creation logic within a transaction
func (r *poolRepository) create(ctx context.Context, tx *ent.Tx, p *pool.Pool) (*ent.Pool, error) {
	created, err := tx.Pool.Create().
		SetPoolID(p.PoolID().String()).
		SetName(p.Name().String()).
		SetDescription(p.Description().String()).
		SetIssuer(p.Issuer().String()).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	return created, nil
}
