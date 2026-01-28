package signingkey

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Update implements [repo.SigningKeyRepository].
func (r *SigningKeyRepository) Update(ctx context.Context, key signingkey.SigningKey) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := r.update(ctx, tx, key); err != nil {
		_ = tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

// UpdateTx implements [repo.SigningKeyRepository].
func (r *SigningKeyRepository) UpdateTx(ctx context.Context, repoTx repo.Tx, key signingkey.SigningKey) error {
	entTx := tx.ExtractEntTx(repoTx)
	if entTx == nil {
		return r.Update(ctx, key)
	}

	return r.update(ctx, entTx, key)
}

// update handles the actual update logic within a transaction
func (r *SigningKeyRepository) update(ctx context.Context, tx *ent.Tx, key signingkey.SigningKey) error {
	if key.ID() == nil {
		return &signingKeyError{message: "signing key ID is required for update"}
	}

	builder := tx.SigningKey.UpdateOneID(key.ID().Int64()).
		SetEncryptedSecret(key.Secret().Bytes())

	if key.Public() != nil {
		builder.SetPublicKey(key.Public().Bytes())
	} else {
		builder.ClearPublicKey()
	}

	_, err := builder.Save(ctx)
	return err
}

// signingKeyError is a simple error type for signing key repository errors
type signingKeyError struct {
	message string
}

func (e *signingKeyError) Error() string {
	return e.message
}
