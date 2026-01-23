package provider

import (
	"context"

	enttx "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Delete deletes a provider by ID.
func (r *Repository) Delete(ctx context.Context, id provider.ProviderInternalID) error {
	return r.client.Provider.DeleteOneID(id.String()).Exec(ctx)
}

// DeleteTx deletes a provider by ID within a transaction.
func (r *Repository) DeleteTx(ctx context.Context, tx repo.Tx, id provider.ProviderInternalID) error {
	entTx := enttx.ExtractEntTx(tx)
	if entTx == nil {
		return r.Delete(ctx, id)
	}

	return entTx.Provider.DeleteOneID(id.String()).Exec(ctx)
}
