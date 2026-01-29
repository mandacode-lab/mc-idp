package poolprovider

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	entpool "github.com/mandacode-com/mandacode-idp/ent/pool"
	entpp "github.com/mandacode-com/mandacode-idp/ent/poolprovider"
	entprovider "github.com/mandacode-com/mandacode-idp/ent/provider"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Delete implements [repo.PoolProviderRepository].
func (r *poolProviderRepository) Delete(ctx context.Context, poolID pool.PoolID, providerID provider.ProviderID) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := r.delete(ctx, tx, poolID, providerID); err != nil {
		_ = tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

// DeleteTx implements [repo.PoolProviderRepository].
func (r *poolProviderRepository) DeleteTx(ctx context.Context, repoTx repo.Tx, poolID pool.PoolID, providerID provider.ProviderID) error {
	entTx := tx.ExtractEntTx(repoTx)
	if entTx == nil {
		return r.Delete(ctx, poolID, providerID)
	}

	return r.delete(ctx, entTx, poolID, providerID)
}

// delete handles the actual deletion logic within a transaction
func (r *poolProviderRepository) delete(ctx context.Context, tx *ent.Tx, poolID pool.PoolID, providerID provider.ProviderID) error {
	// Find the pool to get the internal ID
	poolEntity, err := tx.Pool.Query().
		Where(entpool.PoolIDEQ(poolID.String())).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil // Pool doesn't exist, nothing to delete
		}
		return err
	}

	// Find the provider to get the internal ID
	providerEntity, err := tx.Provider.Query().
		Where(entprovider.ProviderIDEQ(providerID.String())).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil // Provider doesn't exist, nothing to delete
		}
		return err
	}

	// Delete the pool provider
	deleted, err := tx.PoolProvider.Delete().
		Where(
			entpp.PoolIDEQ(poolEntity.ID),
			entpp.ProviderIDEQ(providerEntity.ID),
		).
		Exec(ctx)
	if err != nil {
		return err
	}

	// If nothing was deleted, that's okay (already deleted)
	if deleted == 0 {
		return nil
	}

	return nil
}
