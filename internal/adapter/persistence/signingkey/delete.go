package signingkey

import (
	"context"

	enttx "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Delete deletes a signing key by key ID.
func (r *Repository) Delete(ctx context.Context, keyID signingkey.KeyID) error {
	return r.client.SigningKey.DeleteOneID(keyID.String()).Exec(ctx)
}

// DeleteTx deletes a signing key by key ID within a transaction.
func (r *Repository) DeleteTx(ctx context.Context, tx repo.Tx, keyID signingkey.KeyID) error {
	entTx := enttx.ExtractEntTx(tx)
	if entTx == nil {
		return r.Delete(ctx, keyID)
	}

	return entTx.SigningKey.DeleteOneID(keyID.String()).Exec(ctx)
}
