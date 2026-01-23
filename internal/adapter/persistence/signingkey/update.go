package signingkey

import (
	"context"

	enttx "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Update updates an existing signing key.
func (r *Repository) Update(ctx context.Context, key signingkey.SigningKey) error {
	update := r.client.SigningKey.UpdateOneID(key.KID().String()).
		SetAlgorithm(key.Algorithm()).
		SetStatus(key.Status()).
		SetEncryptedSecret(key.Secret().Bytes())

	if key.Public() != nil {
		update = update.SetPublicKey(key.Public().Bytes())
	} else {
		update = update.ClearPublicKey()
	}

	if key.RotatedAt() != nil {
		update = update.SetRotatedAt(*key.RotatedAt())
	} else {
		update = update.ClearRotatedAt()
	}

	if key.ExpiresAt() != nil {
		update = update.SetExpiresAt(*key.ExpiresAt())
	} else {
		update = update.ClearExpiresAt()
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

	update := entTx.SigningKey.UpdateOneID(key.KID().String()).
		SetAlgorithm(key.Algorithm()).
		SetStatus(key.Status()).
		SetEncryptedSecret(key.Secret().Bytes())

	if key.Public() != nil {
		update = update.SetPublicKey(key.Public().Bytes())
	} else {
		update = update.ClearPublicKey()
	}

	if key.RotatedAt() != nil {
		update = update.SetRotatedAt(*key.RotatedAt())
	} else {
		update = update.ClearRotatedAt()
	}

	if key.ExpiresAt() != nil {
		update = update.SetExpiresAt(*key.ExpiresAt())
	} else {
		update = update.ClearExpiresAt()
	}

	_, err := update.Save(ctx)
	return err
}
