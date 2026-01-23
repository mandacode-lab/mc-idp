package user

import (
	"context"

	enttx "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Delete deletes a user by ID.
func (r *Repository) Delete(ctx context.Context, id user.UserInternalID) error {
	return r.client.User.DeleteOneID(id.String()).Exec(ctx)
}

// DeleteTx deletes a user by ID within a transaction.
func (r *Repository) DeleteTx(ctx context.Context, tx repo.Tx, id user.UserInternalID) error {
	entTx := enttx.ExtractEntTx(tx)
	if entTx == nil {
		return r.Delete(ctx, id)
	}

	return entTx.User.DeleteOneID(id.String()).Exec(ctx)
}
