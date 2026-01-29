package pool

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	entpool "github.com/mandacode-com/mandacode-idp/ent/pool"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Delete implements [repo.PoolRepository].
func (r *poolRepository) Delete(ctx context.Context, poolID pool.PoolID) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := r.delete(ctx, tx, poolID); err != nil {
		_ = tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

// DeleteTx implements [repo.PoolRepository].
func (r *poolRepository) DeleteTx(ctx context.Context, repoTx repo.Tx, poolID pool.PoolID) error {
	entTx := tx.ExtractEntTx(repoTx)
	if entTx == nil {
		return r.Delete(ctx, poolID)
	}

	return r.delete(ctx, entTx, poolID)
}

// delete handles the actual deletion logic within a transaction
func (r *poolRepository) delete(ctx context.Context, tx *ent.Tx, poolID pool.PoolID) error {
	// Find the pool to get the ID
	p, err := tx.Pool.Query().
		Where(entpool.PoolIDEQ(poolID.String())).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil // Already deleted
		}
		return err
	}

	return tx.Pool.DeleteOneID(p.ID).Exec(ctx)
}
