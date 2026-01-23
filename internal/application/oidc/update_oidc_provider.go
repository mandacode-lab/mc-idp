package oidc

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type UpdateOIDCProviderCmd struct {
	ProviderID   provider.ProviderID
	IssuerURL    *provider.IssuerURL
	ClientID     *provider.ClientID
	ClientSecret *provider.EncryptedClientSecret
	RedirectURI  *provider.RedirectURI
	Scopes       []provider.Scope
}

type UpdateOIDCProviderService interface {
	Execute(ctx context.Context, cmd UpdateOIDCProviderCmd) error
}

type updateOIDCProviderService struct {
	providerRepo repo.ProviderRepository
}

func NewUpdateOIDCProviderService(providerRepo repo.ProviderRepository) UpdateOIDCProviderService {
	return &updateOIDCProviderService{
		providerRepo: providerRepo,
	}
}

var _ UpdateOIDCProviderService = (*updateOIDCProviderService)(nil)

func (s *updateOIDCProviderService) Execute(ctx context.Context, cmd UpdateOIDCProviderCmd) error {
	p, err := s.providerRepo.FindByProviderID(ctx, cmd.ProviderID)
	if err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to find provider", err)
	}

	if p == nil {
		return merr.New(merr.ErrNotFound, "provider not found", nil)
	}

	oidc := p.OIDC()
	if oidc == nil {
		return merr.New(merr.ErrNotFound, "OIDC provider not found", nil)
	}

	// Create updated OIDCProvider with new values
	updatedOIDC := provider.NewOIDCProvider(
		getUpdatedIssuerURL(oidc, cmd.IssuerURL),
		getUpdatedClientID(oidc, cmd.ClientID),
		getUpdatedClientSecret(oidc, cmd.ClientSecret),
		getUpdatedRedirectURI(oidc, cmd.RedirectURI),
		getUpdatedScopes(oidc, cmd.Scopes),
		oidc.ProviderID(),
	)

	// Update the Provider with the new OIDCProvider
	p.UpdateOIDC(updatedOIDC)

	if err := s.providerRepo.Update(ctx, p); err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to update provider", err)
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
