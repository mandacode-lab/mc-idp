package signingkey

import (
	"context"

	entsk "github.com/mandacode-com/mandacode-idp/ent/signingkey"
	enttx "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Delete deletes a signing key by key ID.
func (r *Repository) Delete(ctx context.Context, keyID signingkey.KeyID) error {
	return r.client.SigningKey.DeleteOneID(keyID.String()).Exec(ctx)
}

// DeleteWithTx deletes a signing key by key ID within a transaction.
func (r *Repository) DeleteWithTx(ctx context.Context, tx repo.Tx, keyID signingkey.KeyID) error {
	entTx := enttx.ExtractEntTx(tx)
	if entTx == nil {
		return r.Delete(ctx, keyID)
	}

	return entTx.SigningKey.DeleteOneID(keyID.String()).Exec(ctx)
}

// DeleteByPoolID deletes all signing keys for a pool.
func (r *Repository) DeleteByPoolID(ctx context.Context, poolID pool.PoolID) error {
	_, err := r.client.SigningKey.Delete().
		Where(entsk.PoolID(poolID.String())).
		Exec(ctx)
	return err
}
