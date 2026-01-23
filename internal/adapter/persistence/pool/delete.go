package pool

import (
	"context"

	enttx "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Delete deletes a pool by ID.
func (r *Repository) Delete(ctx context.Context, id pool.PoolInternalID) error {
	return r.client.Pool.DeleteOneID(id.String()).Exec(ctx)
}

// DeleteTx deletes a pool by ID within a transaction.
func (r *Repository) DeleteTx(ctx context.Context, tx repo.Tx, id pool.PoolInternalID) error {
	entTx := enttx.ExtractEntTx(tx)
	if entTx == nil {
		return r.Delete(ctx, id)
	}

	return entTx.Pool.DeleteOneID(id.String()).Exec(ctx)
}
