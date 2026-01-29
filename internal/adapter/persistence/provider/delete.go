package provider

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	entprovider "github.com/mandacode-com/mandacode-idp/ent/provider"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Delete implements [repo.ProviderRepository].
func (r *providerRepository) Delete(ctx context.Context, providerID provider.ProviderID) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := r.delete(ctx, tx, providerID); err != nil {
		_ = tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

// DeleteTx implements [repo.ProviderRepository].
func (r *providerRepository) DeleteTx(ctx context.Context, repoTx repo.Tx, providerID provider.ProviderID) error {
	entTx := tx.ExtractEntTx(repoTx)
	if entTx == nil {
		return r.Delete(ctx, providerID)
	}

	return r.delete(ctx, entTx, providerID)
}

// delete handles the actual deletion logic within a transaction
func (r *providerRepository) delete(ctx context.Context, tx *ent.Tx, providerID provider.ProviderID) error {
	// Find the provider to get the ID
	p, err := tx.Provider.Query().
		Where(entprovider.ProviderIDEQ(providerID.String())).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil // Already deleted
		}
		return err
	}

	return tx.Provider.DeleteOneID(p.ID).Exec(ctx)
}
