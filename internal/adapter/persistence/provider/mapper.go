package provider

import (
	"errors"
	"fmt"

	"github.com/mandacode-lab/mc-idp/ent"
	"github.com/mandacode-lab/mc-idp/internal/domain/provider"
)

// toDomain converts an ent.Provider to a domain provider.Provider
func toDomain(p *ent.Provider) (*provider.Provider, error) {
	if p == nil {
		return nil, errors.New("provider entity is nil")
	}

	providerID, err := provider.NewProviderID(p.ProviderID)
	if err != nil {
		return nil, fmt.Errorf("invalid provider_id: %w", err)
	}

	name, err := provider.NewProviderName(p.Name)
	if err != nil {
		return nil, fmt.Errorf("invalid provider name: %w", err)
	}

	var id *provider.ProviderInternalID
	if p.ID > 0 {
		providerInternalID, err := provider.NewProviderInternalID(p.ID)
		if err != nil {
			return nil, fmt.Errorf("invalid provider id: %w", err)
		}
		id = &providerInternalID
	}

	var oidc *provider.OIDCProvider
	if edges := p.Edges.Oidc; edges != nil {
		oidc, err = oidcToDomain(edges)
		if err != nil {
			return nil, fmt.Errorf("invalid OIDC provider: %w", err)
		}
	}

	return provider.NewProvider(
		id,
		providerID,
		name,
		p.ProviderType,
		p.Enabled,
		oidc,
		p.CreatedAt,
		p.UpdatedAt,
	), nil
}

// toDomainList converts a slice of ent.Provider to a slice of domain provider.Provider
func toDomainList(providers []*ent.Provider) ([]*provider.Provider, error) {
	result := make([]*provider.Provider, 0, len(providers))
	for _, p := range providers {
		domain, err := toDomain(p)
		if err != nil {
			return nil, err
		}
		result = append(result, domain)
	}
	return result, nil
}

// oidcToDomain converts an ent.OIDCProvider to a domain provider.OIDCProvider
func oidcToDomain(o *ent.OIDCProvider) (*provider.OIDCProvider, error) {
	if o == nil {
		return nil, errors.New("OIDC provider entity is nil")
	}

	if o.Edges.Provider == nil {
		return nil, errors.New("OIDC provider has no provider edge")
	}

	providerID, err := provider.NewProviderID(o.Edges.Provider.ProviderID)
	if err != nil {
		return nil, fmt.Errorf("invalid provider_id: %w", err)
	}

	issuerURL, err := provider.NewIssuerURL(o.IssuerURL)
	if err != nil {
		return nil, fmt.Errorf("invalid issuer_url: %w", err)
	}

	clientID, err := provider.NewClientID(o.ClientID)
	if err != nil {
		return nil, fmt.Errorf("invalid client_id: %w", err)
	}

	secret, err := provider.NewEncryptedClientSecret(o.EncryptedClientSecret)
	if err != nil {
		return nil, fmt.Errorf("invalid encrypted_client_secret: %w", err)
	}

	redirectURI, err := provider.NewRedirectURI(o.RedirectURI)
	if err != nil {
		return nil, fmt.Errorf("invalid redirect_uri: %w", err)
	}

	scopes := make([]provider.Scope, len(o.Scopes))
	for i, s := range o.Scopes {
		scope, err := provider.NewScope(s)
		if err != nil {
			return nil, fmt.Errorf("invalid scope '%s': %w", s, err)
		}
		scopes[i] = scope
	}

	oidc := provider.NewOIDCProvider(
		issuerURL,
		clientID,
		secret,
		redirectURI,
		scopes,
		providerID,
	)

	return &oidc, nil
}
