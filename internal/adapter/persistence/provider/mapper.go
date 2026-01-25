package provider

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

// toDomain converts an ent.Provider to a domain provider.Provider.
func toDomain(e *ent.Provider) *provider.Provider {
	if e == nil {
		return nil
	}

	var oidc *provider.OIDCProvider
	if e.Edges.Oidc != nil {
		o := e.Edges.Oidc
		scopes := make([]provider.Scope, len(o.Scopes))
		for i, s := range o.Scopes {
			scopes[i] = provider.Scope(s) // Scope is a simple type alias
		}
		// Data from DB is assumed valid, use direct type conversion
		oidcProvider := provider.NewOIDCProvider(
			provider.IssuerURL(o.IssuerURL),
			provider.ClientID(o.ClientID),
			provider.EncryptedClientSecret(o.EncryptedClientSecret),
			provider.RedirectURI(o.RedirectURI),
			scopes,
			provider.ProviderID(o.ProviderID),
		)
		oidc = &oidcProvider
	}

	return provider.NewProvider(
		provider.ProviderInternalID(e.ID),
		provider.ProviderID(e.ProviderID),
		provider.ProviderName(e.Name),
		e.ProviderType,
		e.Enabled,
		oidc,
		e.CreatedAt,
		e.UpdatedAt,
	)
}

// toDomainList converts a slice of ent.Provider to domain providers.
func toDomainList(entities []*ent.Provider) []*provider.Provider {
	result := make([]*provider.Provider, len(entities))
	for i, e := range entities {
		result[i] = toDomain(e)
	}
	return result
}

// scopesToStrings converts domain scopes to string slice.
func scopesToStrings(scopes []provider.Scope) []string {
	result := make([]string, len(scopes))
	for i, s := range scopes {
		result[i] = s.String()
	}
	return result
}
