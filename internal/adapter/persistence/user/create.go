package user

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	entuser "github.com/mandacode-com/mandacode-idp/ent/user"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Create implements [repo.UserRepository].
func (r *UserRepository) Create(ctx context.Context, u *user.User) (*user.User, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, err
	}

	result, err := r.create(ctx, tx, u)
	if err != nil {
		_ = tx.Rollback()
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	// Reload with providers (outside transaction)
	return r.reloadUser(ctx, result)
}

// CreateTx implements [repo.UserRepository].
func (r *UserRepository) CreateTx(ctx context.Context, repoTx repo.Tx, u *user.User) (*user.User, error) {
	entTx := tx.ExtractEntTx(repoTx)
	if entTx == nil {
		return r.Create(ctx, u)
	}

	result, err := r.create(ctx, entTx, u)
	if err != nil {
		return nil, err
	}

	// Reload with providers
	return r.reloadUser(ctx, result)
}

// create handles the actual creation logic within a transaction
func (r *UserRepository) create(ctx context.Context, tx *ent.Tx, u *user.User) (*ent.User, error) {
	created, err := tx.User.Create().
		SetSubject(u.Subject().String()).
		SetPoolID(u.PoolID().Int64()).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	// Create UserProvider entries if any
	if len(u.Providers()) > 0 {
		var creates []*ent.UserProviderCreate
		for providerID, up := range u.Providers() {
			creates = append(creates, tx.UserProvider.Create().
				SetUserID(created.ID).
				SetProviderID(providerID.Int64()).
				SetProviderUID(up.ProviderUID().String()))
		}

		if len(creates) > 0 {
			_, err = tx.UserProvider.CreateBulk(creates...).Save(ctx)
			if err != nil {
				return nil, err
			}
		}
	}

	return created, nil
}

// reloadUser reloads the user with providers edge
func (r *UserRepository) reloadUser(ctx context.Context, u *ent.User) (*user.User, error) {
	result, err := r.client.User.Query().
		Where(entuser.IDEQ(u.ID)).
		WithProviders().
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return toDomain(result), nil
}
