package poolprovider

import (
	"context"

	entpp "github.com/mandacode-com/mandacode-idp/ent/poolprovider"
	entppm "github.com/mandacode-com/mandacode-idp/ent/poolproviderattrmapping"
	enttx "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/poolprovider"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Update updates an existing pool provider.
func (r *Repository) Update(ctx context.Context, pp *poolprovider.PoolProvider) error {
	// Find the pool provider
	e, err := r.client.PoolProvider.Query().
		Where(
			entpp.PoolID(pp.PoolID().String()),
			entpp.ProviderID(pp.ProviderID().String()),
		).
		Only(ctx)
	if err != nil {
		return err
	}

	// Update pool provider
	_, err = r.client.PoolProvider.UpdateOneID(e.ID).
		SetEnabled(pp.Enabled()).
		Save(ctx)
	if err != nil {
		return err
	}

	// Delete existing mappings
	_, err = r.client.PoolProviderAttrMapping.Delete().
		Where(entppm.PoolProviderID(e.ID)).
		Exec(ctx)
	if err != nil {
		return err
	}

	// Create new mappings
	for attrID, mapping := range pp.Mappings() {
		_, err = r.client.PoolProviderAttrMapping.Create().
			SetPoolProviderID(e.ID).
			SetAttributeID(attrID.String()).
			SetProviderAttrName(mapping.ProviderAttrName().String()).
			Save(ctx)
		if err != nil {
			return err
		}
	}

	return nil
}

// UpdateWithTx updates an existing pool provider within a transaction.
func (r *Repository) UpdateWithTx(ctx context.Context, tx repo.Tx, pp *poolprovider.PoolProvider) error {
	entTx := enttx.ExtractEntTx(tx)
	if entTx == nil {
		return r.Update(ctx, pp)
	}

	// Find the pool provider
	e, err := entTx.PoolProvider.Query().
		Where(
			entpp.PoolID(pp.PoolID().String()),
			entpp.ProviderID(pp.ProviderID().String()),
		).
		Only(ctx)
	if err != nil {
		return err
	}

	// Update pool provider
	_, err = entTx.PoolProvider.UpdateOneID(e.ID).
		SetEnabled(pp.Enabled()).
		Save(ctx)
	if err != nil {
		return err
	}

	// Delete existing mappings
	_, err = entTx.PoolProviderAttrMapping.Delete().
		Where(entppm.PoolProviderID(e.ID)).
		Exec(ctx)
	if err != nil {
		return err
	}

	// Create new mappings
	for attrID, mapping := range pp.Mappings() {
		_, err = entTx.PoolProviderAttrMapping.Create().
			SetPoolProviderID(e.ID).
			SetAttributeID(attrID.String()).
			SetProviderAttrName(mapping.ProviderAttrName().String()).
			Save(ctx)
		if err != nil {
			return err
		}
	}

	return nil
}
