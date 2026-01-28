package provider

import (
	"context"
	"time"

	"github.com/mandacode-com/mandacode-idp/ent"
	entoidc "github.com/mandacode-com/mandacode-idp/ent/oidcprovider"
	entprovider "github.com/mandacode-com/mandacode-idp/ent/provider"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Update implements [repo.ProviderRepository].
func (r *ProviderRepository) Update(ctx context.Context, p *provider.Provider) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := r.update(ctx, tx, p); err != nil {
		_ = tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	return nil
}

// UpdateTx implements [repo.ProviderRepository].
func (r *ProviderRepository) UpdateTx(ctx context.Context, repoTx repo.Tx, p *provider.Provider) error {
	entTx := tx.ExtractEntTx(repoTx)
	if entTx == nil {
		return r.Update(ctx, p)
	}

	return r.update(ctx, entTx, p)
}

// update handles the actual update logic within a transaction
func (r *ProviderRepository) update(ctx context.Context, tx *ent.Tx, p *provider.Provider) error {
	if p.ID() == nil {
		return &providerError{message: "provider ID is required for update"}
	}

	// Update provider fields
	_, err := tx.Provider.UpdateOneID(p.ID().Int64()).
		SetName(p.Name().String()).
		SetEnabled(p.Enabled()).
		SetUpdatedAt(time.Now()).
		Save(ctx)
	if err != nil {
		return err
	}

	// Sync OIDC provider
	if err := r.syncOIDCProvider(ctx, tx, p); err != nil {
		return err
	}

	return nil
}

// syncOIDCProvider synchronizes the OIDC provider with the domain model
func (r *ProviderRepository) syncOIDCProvider(ctx context.Context, tx *ent.Tx, p *provider.Provider) error {
	// Get current OIDC provider from database
	currentOIDC, err := tx.OIDCProvider.Query().
		Where(entoidc.HasProviderWith(entprovider.IDEQ(p.ID().Int64()))).
		Only(ctx)

	if err != nil {
		if !ent.IsNotFound(err) {
			return err
		}
		currentOIDC = nil
	}

	// If domain model has OIDC and DB doesn't, create it
	if p.OIDC() != nil && currentOIDC == nil {
		_, err := tx.OIDCProvider.Create().
			SetProviderID(p.ID().Int64()).
			SetIssuerURL(p.OIDC().IssuerURL().String()).
			SetClientID(p.OIDC().ClientID().String()).
			SetEncryptedClientSecret(p.OIDC().ClientSecret().Bytes()).
			SetRedirectURI(p.OIDC().RedirectURI().String()).
			SetScopes(scopeToStringList(p.OIDC().Scopes())).
			Save(ctx)
		return err
	}

	// If domain model has OIDC and DB has it, update it
	if p.OIDC() != nil && currentOIDC != nil {
		_, err := tx.OIDCProvider.UpdateOneID(currentOIDC.ID).
			SetIssuerURL(p.OIDC().IssuerURL().String()).
			SetClientID(p.OIDC().ClientID().String()).
			SetEncryptedClientSecret(p.OIDC().ClientSecret().Bytes()).
			SetRedirectURI(p.OIDC().RedirectURI().String()).
			SetScopes(scopeToStringList(p.OIDC().Scopes())).
			Save(ctx)
		return err
	}

	// If domain model doesn't have OIDC but DB does, delete it
	if p.OIDC() == nil && currentOIDC != nil {
		return tx.OIDCProvider.DeleteOneID(currentOIDC.ID).Exec(ctx)
	}

	return nil
}

// providerError is a simple error type for provider repository errors
type providerError struct {
	message string
}

func (e *providerError) Error() string {
	return e.message
}
