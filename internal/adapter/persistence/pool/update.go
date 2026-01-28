package pool

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Update implements [repo.PoolRepository].
func (r *PoolRepository) Update(ctx context.Context, p *pool.Pool) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := r.update(ctx, tx, p); err != nil {
		_ = tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

// UpdateTx implements [repo.PoolRepository].
func (r *PoolRepository) UpdateTx(ctx context.Context, repoTx repo.Tx, p *pool.Pool) error {
	entTx := tx.ExtractEntTx(repoTx)
	if entTx == nil {
		return r.Update(ctx, p)
	}

	return r.update(ctx, entTx, p)
}

// update handles the actual update logic within a transaction
func (r *PoolRepository) update(ctx context.Context, tx *ent.Tx, p *pool.Pool) error {
	if p.ID() == nil {
		return &poolError{message: "pool ID is required for update"}
	}

	_, err := tx.Pool.UpdateOneID(p.ID().Int64()).
		SetName(p.Name().String()).
		SetDescription(p.Description().String()).
		SetIssuer(p.Issuer().String()).
		Save(ctx)
	return err
}

// poolError is a simple error type for pool repository errors
type poolError struct {
	message string
}

func (e *poolError) Error() string {
	return e.message
}
