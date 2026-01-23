package user

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	entuser "github.com/mandacode-com/mandacode-idp/ent/user"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

// FindByID finds a user by ID.
func (r *Repository) FindByID(ctx context.Context, id user.UserInternalID) (*user.User, error) {
	e, err := r.client.User.Query().
		Where(entuser.ID(id.String())).
		WithAttributes().
		Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toDomain(e), nil
}
