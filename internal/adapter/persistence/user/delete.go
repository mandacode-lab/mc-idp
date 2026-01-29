package user

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	entuser "github.com/mandacode-com/mandacode-idp/ent/user"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Delete implements [repo.UserRepository].
func (r *UserRepository) Delete(ctx context.Context, subject user.Subject) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := r.delete(ctx, tx, subject); err != nil {
		_ = tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

// DeleteTx implements [repo.UserRepository].
func (r *UserRepository) DeleteTx(ctx context.Context, repoTx repo.Tx, subject user.Subject) error {
	entTx := tx.ExtractEntTx(repoTx)
	if entTx == nil {
		return r.Delete(ctx, subject)
	}

	return r.delete(ctx, entTx, subject)
}

// delete handles the actual deletion logic within a transaction
func (r *UserRepository) delete(ctx context.Context, tx *ent.Tx, subject user.Subject) error {
	// Find the user to get the ID
	u, err := tx.User.Query().
		Where(entuser.SubjectEQ(subject.String())).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil // Already deleted
		}
		return err
	}

	return tx.User.DeleteOneID(u.ID).Exec(ctx)
}
