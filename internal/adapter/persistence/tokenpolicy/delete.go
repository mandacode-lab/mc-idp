package tokenpolicy

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	entpool "github.com/mandacode-com/mandacode-idp/ent/pool"
	enttp "github.com/mandacode-com/mandacode-idp/ent/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Delete implements [repo.TokenPolicyRepository].
func (r *tokenPolicyRepository) Delete(ctx context.Context, id tokenpolicy.TokenPolicyID) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := r.delete(ctx, tx, id); err != nil {
		_ = tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

// DeleteTx implements [repo.TokenPolicyRepository].
func (r *tokenPolicyRepository) DeleteTx(ctx context.Context, repoTx repo.Tx, id tokenpolicy.TokenPolicyID) error {
	entTx := tx.ExtractEntTx(repoTx)
	if entTx == nil {
		return r.Delete(ctx, id)
	}

	return r.delete(ctx, entTx, id)
}

// delete handles the actual deletion logic within a transaction
func (r *tokenPolicyRepository) delete(ctx context.Context, tx *ent.Tx, id tokenpolicy.TokenPolicyID) error {
	// Find the token policy to get the ID
	tp, err := tx.TokenPolicy.Query().
		Where(enttp.PolicyIDEQ(id.String())).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil // Already deleted
		}
		return err
	}

	return tx.TokenPolicy.DeleteOneID(tp.ID).Exec(ctx)
}

// DeleteByPoolID implements [repo.TokenPolicyRepository].
func (r *tokenPolicyRepository) DeleteByPoolID(ctx context.Context, poolID pool.PoolID) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}

	// Get pool internal ID
	poolEntity, err := tx.Pool.Query().
		Where(entpool.PoolIDEQ(poolID.String())).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil // Pool doesn't exist
		}
		return err
	}

	// Delete all token policies for this pool
	_, err = tx.TokenPolicy.Delete().
		Where(enttp.PoolIDEQ(poolEntity.ID)).
		Exec(ctx)
	if err != nil {
		_ = tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}
