package poolprovider

import (
	"context"
	"time"

	"github.com/mandacode-com/mandacode-idp/ent"
	entcd "github.com/mandacode-com/mandacode-idp/ent/claimdefinition"
	entpp "github.com/mandacode-com/mandacode-idp/ent/poolprovider"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/poolprovider"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Update implements [repo.PoolProviderRepository].
func (r *PoolProviderRepository) Update(ctx context.Context, pp *poolprovider.PoolProvider) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := r.update(ctx, tx, pp); err != nil {
		_ = tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

// UpdateTx implements [repo.PoolProviderRepository].
func (r *PoolProviderRepository) UpdateTx(ctx context.Context, repoTx repo.Tx, pp *poolprovider.PoolProvider) error {
	entTx := tx.ExtractEntTx(repoTx)
	if entTx == nil {
		return r.Update(ctx, pp)
	}

	return r.update(ctx, entTx, pp)
}

// update handles the actual update logic within a transaction
func (r *PoolProviderRepository) update(ctx context.Context, tx *ent.Tx, pp *poolprovider.PoolProvider) error {
	// Update PoolProvider fields
	_, err := tx.PoolProvider.Update().
		Where(
			entpp.PoolIDEQ(pp.PoolID().Int64()),
			entpp.ProviderIDEQ(pp.ProviderID().Int64()),
		).
		SetEnabled(pp.Enabled()).
		SetUpdatedAt(time.Now()).
		Save(ctx)
	if err != nil {
		return err
	}

	// Sync claim definitions
	return r.syncClaimDefinitions(ctx, tx, pp)
}

// syncClaimDefinitions synchronizes the claim definitions with the domain model
func (r *PoolProviderRepository) syncClaimDefinitions(ctx context.Context, tx *ent.Tx, pp *poolprovider.PoolProvider) error {
	// Get current claim definitions from database
	currentCDs, err := tx.ClaimDefinition.Query().
		Where(entcd.HasPoolProviderWith(
			entpp.PoolIDEQ(pp.PoolID().Int64()),
			entpp.ProviderIDEQ(pp.ProviderID().Int64()),
		)).
		All(ctx)
	if err != nil {
		return err
	}

	// Track which claim definitions still exist
	currentCDMap := make(map[string]*ent.ClaimDefinition)
	for _, cd := range currentCDs {
		currentCDMap[cd.ClaimKey] = cd
	}

	// Create or update claim definitions from domain model
	for _, cd := range pp.ClaimDefinitions() {
		key := cd.ClaimKey().String()
		if existing, found := currentCDMap[key]; found {
			// Update existing
			builder := tx.ClaimDefinition.UpdateOneID(existing.ID).
				SetClaimTarget(cd.ClaimTarget()).
				SetRequired(cd.Required()).
				SetUpdatedAt(time.Now())

			// Conditionally set claim format
			if cd.ClaimFormat() != nil {
				builder.SetClaimFormat(*cd.ClaimFormat())
			}

			if _, err := builder.Save(ctx); err != nil {
				return err
			}
			delete(currentCDMap, key)
		} else {
			// Create new
			ppEntity, err := tx.PoolProvider.Query().
				Where(
					entpp.PoolIDEQ(pp.PoolID().Int64()),
					entpp.ProviderIDEQ(pp.ProviderID().Int64()),
				).
				Only(ctx)
			if err != nil {
				return err
			}

			builder := tx.ClaimDefinition.Create().
				SetPoolProvider(ppEntity).
				SetClaimKey(cd.ClaimKey().String()).
				SetClaimTarget(cd.ClaimTarget()).
				SetRequired(cd.Required()).
				SetCreatedAt(time.Now()).
				SetUpdatedAt(time.Now())

			// Conditionally set claim format
			if cd.ClaimFormat() != nil {
				builder.SetClaimFormat(*cd.ClaimFormat())
			}

			if _, err := builder.Save(ctx); err != nil {
				return err
			}
		}
	}

	// Delete claim definitions that are no longer in domain model
	for _, cd := range currentCDMap {
		if err := tx.ClaimDefinition.DeleteOneID(cd.ID).Exec(ctx); err != nil {
			return err
		}
	}

	return nil
}
