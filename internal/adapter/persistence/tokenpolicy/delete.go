package tokenpolicy

import (
	"context"

	enttp "github.com/mandacode-com/mandacode-idp/ent/tokenpolicy"
	enttx "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	domainpolicy "github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Delete deletes a token policy by ID.
func (r *Repository) Delete(ctx context.Context, id domainpolicy.TokenPolicyID) error {
	return r.client.TokenPolicy.DeleteOneID(id.String()).Exec(ctx)
}

// DeleteTx deletes a token policy by ID within a transaction.
func (r *Repository) DeleteTx(ctx context.Context, tx repo.Tx, id domainpolicy.TokenPolicyID) error {
	entTx := enttx.ExtractEntTx(tx)
	if entTx == nil {
		return r.Delete(ctx, id)
	}

	return entTx.TokenPolicy.DeleteOneID(id.String()).Exec(ctx)
}

// DeleteByPoolID deletes all token policies for a pool.
func (r *Repository) DeleteByPoolID(ctx context.Context, poolID pool.PoolID) error {
	_, err := r.client.TokenPolicy.Delete().
		Where(enttp.PoolID(poolID.String())).
		Exec(ctx)
	return err
}
