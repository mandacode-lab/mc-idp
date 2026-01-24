package provider

import (
	"context"

	enttx "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Create creates a new provider.
func (r *Repository) Create(ctx context.Context, p *provider.Provider) error {
	_, err := r.client.Provider.Create().
		SetID(p.InternalID().String()).
		SetProviderID(p.ProviderID().String()).
		SetName(p.Name().String()).
		SetProviderType(p.Provider()).
		SetEnabled(p.Enabled()).
		Save(ctx)
	if err != nil {
		return err
	}

	// Create OIDC provider if exists
	if p.OIDC() != nil {
		oidc := p.OIDC()
		_, err = r.client.OIDCProvider.Create().
			SetProviderID(p.InternalID().String()).
			SetIssuerURL(oidc.IssuerURL().String()).
			SetClientID(oidc.ClientID().String()).
			SetEncryptedClientSecret(oidc.ClientSecret().Bytes()).
			SetRedirectURI(oidc.RedirectURI().String()).
			SetScopes(scopesToStrings(oidc.Scopes())).
			Save(ctx)
		if err != nil {
			return err
		}
	}

	return nil
}

// CreateTx creates a new provider within a transaction.
func (r *Repository) CreateTx(ctx context.Context, tx repo.Tx, p *provider.Provider) error {
	entTx := enttx.ExtractEntTx(tx)
	if entTx == nil {
		return r.Create(ctx, p)
	}

	_, err := entTx.Provider.Create().
		SetID(p.InternalID().String()).
		SetProviderID(p.ProviderID().String()).
		SetName(p.Name().String()).
		SetProviderType(p.Provider()).
		SetEnabled(p.Enabled()).
		Save(ctx)
	if err != nil {
		return err
	}

	// Create OIDC provider if exists
	if p.OIDC() != nil {
		oidc := p.OIDC()
		_, err = entTx.OIDCProvider.Create().
			SetProviderID(p.InternalID().String()).
			SetIssuerURL(oidc.IssuerURL().String()).
			SetClientID(oidc.ClientID().String()).
			SetEncryptedClientSecret(oidc.ClientSecret().Bytes()).
			SetRedirectURI(oidc.RedirectURI().String()).
			SetScopes(scopesToStrings(oidc.Scopes())).
			Save(ctx)
		if err != nil {
			return err
		}
	}

	return nil
}
