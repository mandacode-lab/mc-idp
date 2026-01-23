package user

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	entuser "github.com/mandacode-com/mandacode-idp/ent/user"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

// FindBySubject finds a user by subject.
func (r *Repository) FindBySubject(ctx context.Context, subject user.Subject) (*user.User, error) {
	e, err := r.client.User.Query().
		Where(entuser.Subject(subject.String())).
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
