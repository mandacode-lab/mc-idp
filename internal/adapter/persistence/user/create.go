package user

import (
	"context"

	enttx "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Create creates a new user.
func (r *Repository) Create(ctx context.Context, u *user.User) error {
	_, err := r.client.User.Create().
		SetID(u.InternalID().String()).
		SetSubject(u.Subject().String()).
		SetPoolID(u.PoolID().String()).
		SetRoles(rolesToStrings(u.Roles())).
		Save(ctx)

	return err
}

// CreateTx creates a new user within a transaction.
func (r *Repository) CreateTx(ctx context.Context, tx repo.Tx, u *user.User) error {
	entTx := enttx.ExtractEntTx(tx)
	if entTx == nil {
		return r.Create(ctx, u)
	}

	_, err := entTx.User.Create().
		SetID(u.InternalID().String()).
		SetSubject(u.Subject().String()).
		SetPoolID(u.PoolID().String()).
		SetRoles(rolesToStrings(u.Roles())).
		Save(ctx)

	return err
}
