package profile

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/profile"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Delete implements [repo.ProfileRepository].
func (r *profileRepository) Delete(ctx context.Context, id profile.ProfileInternalID) error {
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

// DeleteTx implements [repo.ProfileRepository].
func (r *profileRepository) DeleteTx(ctx context.Context, repoTx repo.Tx, id profile.ProfileInternalID) error {
	entTx := tx.ExtractEntTx(repoTx)
	if entTx == nil {
		return r.Delete(ctx, id)
	}

	return r.delete(ctx, entTx, id)
}

// delete handles the actual deletion logic within a transaction
func (r *profileRepository) delete(ctx context.Context, tx *ent.Tx, id profile.ProfileInternalID) error {
	err := tx.Profile.DeleteOneID(id.Int64()).Exec(ctx)
	if err != nil {
		return err
	}

	return nil
}
