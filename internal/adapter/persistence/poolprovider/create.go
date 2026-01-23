package poolprovider

import (
	"context"

	"github.com/google/uuid"
	enttx "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/poolprovider"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Create creates a new pool provider.
func (r *Repository) Create(ctx context.Context, pp *poolprovider.PoolProvider) error {
	// Create pool provider
	created, err := r.client.PoolProvider.Create().
		SetID(uuid.NewString()).
		SetPoolID(pp.PoolID().String()).
		SetProviderID(pp.ProviderID().String()).
		SetEnabled(pp.Enabled()).
		Save(ctx)
	if err != nil {
		return err
	}

	// Create attribute mappings
	for attrID, mapping := range pp.Mappings() {
		_, err = r.client.PoolProviderAttrMapping.Create().
			SetPoolProviderID(created.ID).
			SetAttributeID(attrID.String()).
			SetProviderAttrName(mapping.ProviderAttrName().String()).
			Save(ctx)
		if err != nil {
			return err
		}
	}

	return nil
}

// CreateWithTx creates a new pool provider within a transaction.
func (r *Repository) CreateWithTx(ctx context.Context, tx repo.Tx, pp *poolprovider.PoolProvider) error {
	entTx := enttx.ExtractEntTx(tx)
	if entTx == nil {
		return r.Create(ctx, pp)
	}

	// Create pool provider
	created, err := entTx.PoolProvider.Create().
		SetID(uuid.NewString()).
		SetPoolID(pp.PoolID().String()).
		SetProviderID(pp.ProviderID().String()).
		SetEnabled(pp.Enabled()).
		Save(ctx)
	if err != nil {
		return err
	}

	// Create attribute mappings
	for attrID, mapping := range pp.Mappings() {
		_, err = entTx.PoolProviderAttrMapping.Create().
			SetPoolProviderID(created.ID).
			SetAttributeID(attrID.String()).
			SetProviderAttrName(mapping.ProviderAttrName().String()).
			Save(ctx)
		if err != nil {
			return err
		}
	}

	return nil
}
