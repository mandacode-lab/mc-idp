package oidc

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider/oidc"
)

type UpdateOIDCProviderInput struct {
	ProviderID   string
	IssuerURL    *string
	ClientID     *string
	ClientSecret *string
	RedirectURI  *string
	Scopes       []string
}

type UpdateOIDCProviderResult struct {
	OIDCProvider *oidc.OIDCProvider
}

func (s *service) UpdateOIDCProvider(ctx context.Context, input UpdateOIDCProviderInput) (*UpdateOIDCProviderResult, error) {
	if input.ProviderID == "" {
		return nil, errors.New("provider ID is required")
	}

	oidcProvider, err := s.oidcProviderRepo.FindByProviderID(ctx, provider.NewProviderID(input.ProviderID))
	if err != nil {
		return nil, err
	}

	if oidcProvider == nil {
		return nil, errors.New("OIDC provider not found")
	}

	// OIDC provider doesn't have update methods, so we need to recreate
	issuerURL := oidcProvider.IssuerURL()
	clientID := oidcProvider.ClientID()
	clientSecret := oidcProvider.ClientSecret()
	redirectURL := oidcProvider.RedirectURL()
	scopes := oidcProvider.Scopes()

	if input.IssuerURL != nil {
		if *input.IssuerURL == "" {
			return nil, errors.New("issuer URL cannot be empty")
		}
		issuerURL = oidc.NewIssuerURL(*input.IssuerURL)
	}

	if input.ClientID != nil {
		if *input.ClientID == "" {
			return nil, errors.New("client ID cannot be empty")
		}
		clientID = oidc.NewClientID(*input.ClientID)
	}

	if input.ClientSecret != nil {
		if *input.ClientSecret == "" {
			return nil, errors.New("client secret cannot be empty")
		}
		clientSecret = oidc.NewClientSecret(*input.ClientSecret)
	}

	if input.RedirectURI != nil {
		if *input.RedirectURI == "" {
			return nil, errors.New("redirect URL cannot be empty")
		}
		redirectURL = oidc.NewRedirectURI(*input.RedirectURI)
	}

	if input.Scopes != nil {
		scopes = make([]oidc.Scope, len(input.Scopes))
		for i, scope := range input.Scopes {
			scopes[i] = oidc.NewScope(scope)
		}
	}

	updatedOIDCProvider := oidc.NewOIDCProvider(
		issuerURL,
		clientID,
		clientSecret,
		redirectURL,
		scopes,
		provider.NewProviderID(input.ProviderID),
	)

	if err := s.oidcProviderRepo.Update(ctx, updatedOIDCProvider); err != nil {
		return nil, err
	}

	return &UpdateOIDCProviderResult{
		OIDCProvider: updatedOIDCProvider,
	}, nil
}
