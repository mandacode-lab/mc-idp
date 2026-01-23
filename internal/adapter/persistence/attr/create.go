package attr

import (
	"context"

	enttx "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Create creates a new attribute.
func (r *Repository) Create(ctx context.Context, a *attr.Attribute) error {
	_, err := r.client.Attribute.Create().
		SetID(a.InternalID().String()).
		SetName(a.Name().String()).
		SetDataType(a.DataType()).
		SetSystem(a.System()).
		Save(ctx)

	return err
}

// CreateTx creates a new attribute within a transaction.
func (r *Repository) CreateTx(ctx context.Context, tx repo.Tx, a *attr.Attribute) error {
	entTx := enttx.ExtractEntTx(tx)
	if entTx == nil {
		return r.Create(ctx, a)
	}

	_, err := entTx.Attribute.Create().
		SetID(a.InternalID().String()).
		SetName(a.Name().String()).
		SetDataType(a.DataType()).
		SetSystem(a.System()).
		Save(ctx)

	return err
}
