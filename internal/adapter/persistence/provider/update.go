package provider

import (
	"context"

	entoidc "github.com/mandacode-com/mandacode-idp/ent/oidcprovider"
	enttx "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Update updates an existing provider.
func (r *Repository) Update(ctx context.Context, p *provider.Provider) error {
	_, err := r.client.Provider.UpdateOneID(p.InternalID().String()).
		SetName(p.Name().String()).
		SetProvider(p.Provider()).
		SetEnabled(p.Enabled()).
		Save(ctx)
	if err != nil {
		return err
	}

	// Update OIDC provider if exists
	if p.OIDC() != nil {
		oidc := p.OIDC()
		_, err = r.client.OIDCProvider.Update().
			Where(entoidc.ProviderID(p.InternalID().String())).
			SetIssuerURL(oidc.IssuerURL().String()).
			SetClientID(oidc.ClientID().String()).
			SetEncryptedClientSecret(oidc.ClientSecret().String()).
			SetRedirectURI(oidc.RedirectURI().String()).
			SetScopes(scopesToStrings(oidc.Scopes())).
			Save(ctx)
		if err != nil {
			return err
		}
	}

	return nil
}

// UpdateTx updates an existing provider within a transaction.
func (r *Repository) UpdateTx(ctx context.Context, tx repo.Tx, p *provider.Provider) error {
	entTx := enttx.ExtractEntTx(tx)
	if entTx == nil {
		return r.Update(ctx, p)
	}

	_, err := entTx.Provider.UpdateOneID(p.InternalID().String()).
		SetName(p.Name().String()).
		SetProvider(p.Provider()).
		SetEnabled(p.Enabled()).
		Save(ctx)
	if err != nil {
		return err
	}

	// Update OIDC provider if exists
	if p.OIDC() != nil {
		oidc := p.OIDC()
		_, err = entTx.OIDCProvider.Update().
			Where(entoidc.ProviderID(p.InternalID().String())).
			SetIssuerURL(oidc.IssuerURL().String()).
			SetClientID(oidc.ClientID().String()).
			SetEncryptedClientSecret(oidc.ClientSecret().String()).
			SetRedirectURI(oidc.RedirectURI().String()).
			SetScopes(scopesToStrings(oidc.Scopes())).
			Save(ctx)
		if err != nil {
			return err
		}
	}

	return nil
}
