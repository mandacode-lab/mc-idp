package userprovider

import (
	"context"

	entup "github.com/mandacode-com/mandacode-idp/ent/userprovider"
	enttx "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

func (r *Repository) Delete(ctx context.Context, userID user.UserInternalID, providerID provider.ProviderInternalID) error {
	_, err := r.client.UserProvider.Delete().
		Where(
			entup.UserID(userID.String()),
			entup.ProviderID(providerID.String()),
		).
		Exec(ctx)

	return err
}

func (r *Repository) DeleteTx(ctx context.Context, tx repo.Tx, userID user.UserInternalID, providerID provider.ProviderInternalID) error {
	entTx := enttx.ExtractEntTx(tx)
	if entTx == nil {
		return r.Delete(ctx, userID, providerID)
	}

	_, err := entTx.UserProvider.Delete().
		Where(
			entup.UserID(userID.String()),
			entup.ProviderID(providerID.String()),
		).
		Exec(ctx)

	return err
}

func (r *Repository) DeleteByUserID(ctx context.Context, userID user.UserInternalID) error {
	_, err := r.client.UserProvider.Delete().
		Where(entup.UserID(userID.String())).
		Exec(ctx)

	return err
}

func (r *Repository) DeleteByUserIDTx(ctx context.Context, tx repo.Tx, userID user.UserInternalID) error {
	entTx := enttx.ExtractEntTx(tx)
	if entTx == nil {
		return r.DeleteByUserID(ctx, userID)
	}

	_, err := entTx.UserProvider.Delete().
		Where(entup.UserID(userID.String())).
		Exec(ctx)

	return err
}
