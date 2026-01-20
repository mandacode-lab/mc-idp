package oidc

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// UpdateOIDCProvider implements [service.OIDCProviderService].
func (s *Service) UpdateOIDCProvider(ctx context.Context, input service.UpdateOIDCProviderCmd) error {
	p, err := s.providerRepo.FindByID(ctx, input.ProviderID)
	if err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to find OIDC provider", err)
	}

	if p == nil {
		return merr.New(merr.ErrNotFound, "OIDC provider not found", nil)
	}

	oidc := p.OIDC()
	if oidc == nil {
		return merr.New(merr.ErrNotFound, "OIDC provider not found", nil)
	}

	// Create updated OIDCProvider with new values
	updatedOIDC := provider.NewOIDCProvider(
		getUpdatedIssuerURL(oidc, input.IssuerURL),
		getUpdatedClientID(oidc, input.ClientID),
		getUpdatedClientSecret(oidc, input.ClientSecret),
		getUpdatedRedirectURI(oidc, input.RedirectURI),
		getUpdatedScopes(oidc, input.Scopes),
		oidc.ProviderID(),
	)

	// Update the Provider with the new OIDCProvider
	p.UpdateOIDC(updatedOIDC)

	if err := s.providerRepo.Update(ctx, p); err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to update OIDC provider", err)
	}

	return nil
}

func getUpdatedIssuerURL(oidc *provider.OIDCProvider, issuerURL *provider.IssuerURL) provider.IssuerURL {
	if issuerURL != nil {
		return *issuerURL
	}
	return oidc.IssuerURL()
}

func getUpdatedClientID(oidc *provider.OIDCProvider, clientID *provider.ClientID) provider.ClientID {
	if clientID != nil {
		return *clientID
	}
	return oidc.ClientID()
}

func getUpdatedClientSecret(oidc *provider.OIDCProvider, clientSecret *provider.EncryptedClientSecret) provider.EncryptedClientSecret {
	if clientSecret != nil {
		return *clientSecret
	}
	return oidc.ClientSecret()
}

func getUpdatedRedirectURI(oidc *provider.OIDCProvider, redirectURI *provider.RedirectURI) provider.RedirectURI {
	if redirectURI != nil {
		return *redirectURI
	}
	return oidc.RedirectURI()
}

func getUpdatedScopes(oidc *provider.OIDCProvider, scopes []provider.Scope) []provider.Scope {
	if scopes != nil {
		return scopes
	}
	return oidc.Scopes()
}
