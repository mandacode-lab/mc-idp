package user

import (
	"context"

	entuser "github.com/mandacode-com/mandacode-idp/ent/user"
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

// DeleteBySubject deletes a user by Subject.
func (r *Repository) DeleteBySubject(ctx context.Context, subject user.Subject) error {
	// Find user by subject to get internal ID
	u, err := r.client.User.Query().Where(entuser.Subject(subject.String())).Only(ctx)
	if err != nil {
		return err
	}

	return r.client.User.DeleteOneID(u.ID).Exec(ctx)
}

// DeleteBySubjectTx deletes a user by Subject within a transaction.
func (r *Repository) DeleteBySubjectTx(ctx context.Context, tx repo.Tx, subject user.Subject) error {
	entTx := enttx.ExtractEntTx(tx)
	if entTx == nil {
		return r.DeleteBySubject(ctx, subject)
	}

	// Find user by subject to get internal ID
	u, err := entTx.User.Query().Where(entuser.Subject(subject.String())).Only(ctx)
	if err != nil {
		return err
	}

	return entTx.User.DeleteOneID(u.ID).Exec(ctx)
}
