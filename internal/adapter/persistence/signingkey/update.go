package signingkey

import (
	"context"

	enttx "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Update updates an existing signing key.
func (r *Repository) Update(ctx context.Context, key signingkey.SigningKey) error {
	update := r.client.SigningKey.UpdateOneID(key.InternalID().String()).
		SetAlgorithm(key.Algorithm()).
		SetEncryptedSecret(key.Secret().Bytes())

	if key.Public() != nil {
		update = update.SetPublicKey(key.Public().Bytes())
	} else {
		update = update.ClearPublicKey()
	}

	_, err := update.Save(ctx)
	return err
}

// UpdateTx updates an existing signing key within a transaction.
func (r *Repository) UpdateTx(ctx context.Context, tx repo.Tx, key signingkey.SigningKey) error {
	entTx := enttx.ExtractEntTx(tx)
	if entTx == nil {
		return r.Update(ctx, key)
	}

	update := entTx.SigningKey.UpdateOneID(key.InternalID().String()).
		SetAlgorithm(key.Algorithm()).
		SetEncryptedSecret(key.Secret().Bytes())

	if key.Public() != nil {
		update = update.SetPublicKey(key.Public().Bytes())
	} else {
		update = update.ClearPublicKey()
	}

	_, err := update.Save(ctx)
	return err
}
