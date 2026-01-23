package poolprovider

import (
	"context"

	entpp "github.com/mandacode-com/mandacode-idp/ent/poolprovider"
	enttx "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Delete deletes a pool provider by pool ID and provider ID.
func (r *Repository) Delete(ctx context.Context, poolID pool.PoolInternalID, providerID provider.ProviderInternalID) error {
	_, err := r.client.PoolProvider.Delete().
		Where(
			entpp.PoolID(poolID.String()),
			entpp.ProviderID(providerID.String()),
		).
		Exec(ctx)
	return err
}

// DeleteTx deletes a pool provider by pool ID and provider ID within a transaction.
func (r *Repository) DeleteTx(ctx context.Context, tx repo.Tx, poolID pool.PoolInternalID, providerID provider.ProviderInternalID) error {
	entTx := enttx.ExtractEntTx(tx)
	if entTx == nil {
		return r.Delete(ctx, poolID, providerID)
	}

	_, err := entTx.PoolProvider.Delete().
		Where(
			entpp.PoolID(poolID.String()),
			entpp.ProviderID(providerID.String()),
		).
		Exec(ctx)
	return err
}
