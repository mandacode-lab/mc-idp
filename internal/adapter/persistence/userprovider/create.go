package userprovider

import (
	"context"

	enttx "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/userprovider"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

func (r *Repository) Create(ctx context.Context, up *userprovider.UserProvider) error {
	_, err := r.client.UserProvider.Create().
		SetUserID(up.UserID().String()).
		SetProviderID(up.ProviderID().String()).
		SetProviderUID(up.ProviderUID().String()).
		Save(ctx)

	return err
}

func (r *Repository) CreateTx(ctx context.Context, tx repo.Tx, up *userprovider.UserProvider) error {
	entTx := enttx.ExtractEntTx(tx)
	if entTx == nil {
		return r.Create(ctx, up)
	}

	_, err := entTx.UserProvider.Create().
		SetUserID(up.UserID().String()).
		SetProviderID(up.ProviderID().String()).
		SetProviderUID(up.ProviderUID().String()).
		Save(ctx)

	return err
}
