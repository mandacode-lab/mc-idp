package user

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	entuserprovider "github.com/mandacode-com/mandacode-idp/ent/userprovider"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Update implements [repo.UserRepository].
func (r *UserRepository) Update(ctx context.Context, u *user.User) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := r.update(ctx, tx, u); err != nil {
		_ = tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

// UpdateTx implements [repo.UserRepository].
func (r *UserRepository) UpdateTx(ctx context.Context, repoTx repo.Tx, u *user.User) error {
	entTx := tx.ExtractEntTx(repoTx)
	if entTx == nil {
		return r.Update(ctx, u)
	}

	return r.update(ctx, entTx, u)
}

// update handles the actual update logic within a transaction
func (r *UserRepository) update(ctx context.Context, tx *ent.Tx, u *user.User) error {
	if u.ID() == nil {
		return &userError{message: "user ID is required for update"}
	}

	// Update User's updated_at timestamp
	_, err := tx.User.UpdateOneID(u.ID().Int64()).
		Save(ctx)
	if err != nil {
		return err
	}

	// Sync UserProviders
	return r.syncUserProviders(ctx, tx, u)
}

// syncUserProviders synchronizes UserProviders with the domain model
func (r *UserRepository) syncUserProviders(ctx context.Context, tx *ent.Tx, u *user.User) error {
	// Get current UserProviders from DB
	dbProviders, err := tx.UserProvider.Query().
		Where(entuserprovider.UserIDEQ(u.ID().Int64())).
		All(ctx)
	if err != nil {
		return err
	}

	// Build map of DB providers by provider ID
	dbProviderMap := make(map[int64]*ent.UserProvider)
	for _, up := range dbProviders {
		dbProviderMap[up.ProviderID] = up
	}

	// Build map of domain providers by provider ID
	domainProviders := u.Providers()

	// Find and create new providers
	for providerID := range domainProviders {
		if _, exists := dbProviderMap[int64(providerID)]; !exists {
			up := domainProviders[providerID]
			_, err := tx.UserProvider.Create().
				SetUserID(u.ID().Int64()).
				SetProviderID(int64(providerID)).
				SetProviderUID(up.ProviderUID().String()).
				Save(ctx)
			if err != nil {
				return err
			}
		}
	}

	// Find and delete removed providers
	for providerID, up := range dbProviderMap {
		providerInternalID := provider.ProviderInternalID(providerID)
		if _, exists := domainProviders[providerInternalID]; !exists {
			err := tx.UserProvider.DeleteOneID(up.ID).Exec(ctx)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

// userError is a simple error type for user repository errors
type userError struct {
	message string
}

func (e *userError) Error() string {
	return e.message
}
