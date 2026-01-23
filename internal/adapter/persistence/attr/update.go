package attr

import (
	"context"

	enttx "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Update updates an existing attribute.
func (r *Repository) Update(ctx context.Context, a *attr.Attribute) error {
	_, err := r.client.Attribute.UpdateOneID(a.InternalID().String()).
		SetName(a.Name().String()).
		SetDataType(a.DataType()).
		SetSystem(a.System()).
		Save(ctx)

	return err
}

// UpdateTx updates an existing attribute within a transaction.
func (r *Repository) UpdateTx(ctx context.Context, tx repo.Tx, a *attr.Attribute) error {
	entTx := enttx.ExtractEntTx(tx)
	if entTx == nil {
		return r.Update(ctx, a)
	}

	_, err := entTx.Attribute.UpdateOneID(a.InternalID().String()).
		SetName(a.Name().String()).
		SetDataType(a.DataType()).
		SetSystem(a.System()).
		Save(ctx)

	return err
}
