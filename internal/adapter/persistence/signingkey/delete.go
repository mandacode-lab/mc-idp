package signingkey

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	entkey "github.com/mandacode-com/mandacode-idp/ent/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Delete implements [repo.SigningKeyRepository].
func (r *SigningKeyRepository) Delete(ctx context.Context, keyID signingkey.KeyID) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := r.delete(ctx, tx, keyID); err != nil {
		_ = tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

// DeleteTx implements [repo.SigningKeyRepository].
func (r *SigningKeyRepository) DeleteTx(ctx context.Context, repoTx repo.Tx, keyID signingkey.KeyID) error {
	entTx := tx.ExtractEntTx(repoTx)
	if entTx == nil {
		return r.Delete(ctx, keyID)
	}

	return r.delete(ctx, entTx, keyID)
}

// delete handles the actual deletion logic within a transaction
func (r *SigningKeyRepository) delete(ctx context.Context, tx *ent.Tx, keyID signingkey.KeyID) error {
	// Find the signing key to get the ID
	k, err := tx.SigningKey.Query().
		Where(entkey.KeyIDEQ(keyID.String())).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil // Already deleted
		}
		return err
	}

	return tx.SigningKey.DeleteOneID(k.ID).Exec(ctx)
}
