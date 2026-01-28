package poolprovider

import (
	"context"
	"time"

	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/poolprovider"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Create implements [repo.PoolProviderRepository].
func (r *PoolProviderRepository) Create(ctx context.Context, pp *poolprovider.PoolProvider) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := r.create(ctx, tx, pp); err != nil {
		_ = tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

// CreateTx implements [repo.PoolProviderRepository].
func (r *PoolProviderRepository) CreateTx(ctx context.Context, repoTx repo.Tx, pp *poolprovider.PoolProvider) error {
	entTx := tx.ExtractEntTx(repoTx)
	if entTx == nil {
		return r.Create(ctx, pp)
	}

	return r.create(ctx, entTx, pp)
}

// create handles the actual creation logic within a transaction
func (r *PoolProviderRepository) create(ctx context.Context, tx *ent.Tx, pp *poolprovider.PoolProvider) error {
	now := time.Now()

	created, err := tx.PoolProvider.Create().
		SetPoolID(pp.PoolID().Int64()).
		SetProviderID(pp.ProviderID().Int64()).
		SetEnabled(pp.Enabled()).
		SetCreatedAt(now).
		SetUpdatedAt(now).
		Save(ctx)
	if err != nil {
		return err
	}

	// Create claim definitions
	for _, cd := range pp.ClaimDefinitions() {
		builder := tx.ClaimDefinition.Create().
			SetPoolProvider(created).
			SetClaimKey(cd.ClaimKey().String()).
			SetClaimTarget(cd.ClaimTarget()).
			SetRequired(cd.Required()).
			SetCreatedAt(now).
			SetUpdatedAt(now)

		// Conditionally set claim format if present
		if cd.ClaimFormat() != nil {
			builder.SetClaimFormat(*cd.ClaimFormat())
		}

		if _, err := builder.Save(ctx); err != nil {
			return err
		}
	}

	return nil
}
