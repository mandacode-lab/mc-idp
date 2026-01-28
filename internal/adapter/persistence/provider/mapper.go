package provider

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

// toDomain converts an ent.Provider to a domain provider.Provider
func toDomain(p *ent.Provider) *provider.Provider {
	if p == nil {
		return nil
	}

	var oidc *provider.OIDCProvider
	if edges := p.Edges.Oidc; edges != nil {
		oidc = oidcToDomain(edges)
	}

	return provider.NewProvider(
		newProviderInternalID(p.ID),
		provider.ProviderID(p.ProviderID),
		provider.ProviderName(p.Name),
		p.ProviderType,
		p.Enabled,
		oidc,
		p.CreatedAt,
		p.UpdatedAt,
	)
}

// toDomainList converts a slice of ent.Provider to a slice of domain provider.Provider
func toDomainList(providers []*ent.Provider) []*provider.Provider {
	result := make([]*provider.Provider, len(providers))
	for i, p := range providers {
		result[i] = toDomain(p)
	}
	return result
}

// oidcToDomain converts an ent.OIDCProvider to a domain provider.OIDCProvider
func oidcToDomain(o *ent.OIDCProvider) *provider.OIDCProvider {
	if o == nil {
		return nil
	}

	scopes := make([]provider.Scope, len(o.Scopes))
	for i, s := range o.Scopes {
		scopes[i] = provider.Scope(s)
	}

	oidc := provider.NewOIDCProvider(
		provider.IssuerURL(o.IssuerURL),
		provider.ClientID(o.ClientID),
		provider.EncryptedClientSecret(o.EncryptedClientSecret),
		provider.RedirectURI(o.RedirectURI),
		scopes,
		provider.ProviderID(o.Edges.Provider.ProviderID),
	)

	return &oidc
}

func newProviderInternalID(id int64) *provider.ProviderInternalID {
	pid := provider.ProviderInternalID(id)
	return &pid
}
