package attr

import (
	"context"

	enttx "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Delete deletes an attribute by ID.
func (r *Repository) Delete(ctx context.Context, id attr.AttributeID) error {
	return r.client.Attribute.DeleteOneID(id.String()).Exec(ctx)
}

// DeleteWithTx deletes an attribute by ID within a transaction.
func (r *Repository) DeleteWithTx(ctx context.Context, tx repo.Tx, id attr.AttributeID) error {
	entTx := enttx.ExtractEntTx(tx)
	if entTx == nil {
		return r.Delete(ctx, id)
	}

	return entTx.Attribute.DeleteOneID(id.String()).Exec(ctx)
}
