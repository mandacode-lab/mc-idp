package user

import (
	"context"

	enttx "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Update updates an existing user.
func (r *Repository) Update(ctx context.Context, u *user.User) error {
	_, err := r.client.User.UpdateOneID(u.ID().String()).
		SetSubject(u.Subject().String()).
		SetRoles(rolesToStrings(u.Roles())).
		Save(ctx)

	return err
}

// UpdateWithTx updates an existing user within a transaction.
func (r *Repository) UpdateWithTx(ctx context.Context, tx repo.Tx, u *user.User) error {
	entTx := enttx.ExtractEntTx(tx)
	if entTx == nil {
		return r.Update(ctx, u)
	}

	_, err := entTx.User.UpdateOneID(u.ID().String()).
		SetSubject(u.Subject().String()).
		SetRoles(rolesToStrings(u.Roles())).
		Save(ctx)

	return err
}
