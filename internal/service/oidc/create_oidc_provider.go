package oidc

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider/oidc"
)

type CreateOIDCProviderInput struct {
	ProviderID   string
	IssuerURL    string
	ClientID     string
	ClientSecret string
	RedirectURI  string
	Scopes       []string
}

type CreateOIDCProviderResult struct {
	ProviderID string
}

func (s *service) CreateOIDCProvider(ctx context.Context, input CreateOIDCProviderInput) (*CreateOIDCProviderResult, error) {
	if input.ProviderID == "" {
		return nil, errors.New("provider ID is required")
	}

	if input.IssuerURL == "" {
		return nil, errors.New("issuer URL is required")
	}

	if input.ClientID == "" {
		return nil, errors.New("client ID is required")
	}

	if input.ClientSecret == "" {
		return nil, errors.New("client secret is required")
	}

	if input.RedirectURI == "" {
		return nil, errors.New("redirect URL is required")
	}

	// Verify provider exists
	p, err := s.providerRepo.FindByID(ctx, provider.NewProviderID(input.ProviderID))
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errors.New("provider not found")
	}

	// Verify provider type is OIDC
	if p.Provider() != provider.AuthProviderTypeOIDC {
		return nil, errors.New("provider type must be OIDC")
	}

	// Check if OIDC provider already exists for this provider
	existing, err := s.oidcProviderRepo.FindByProviderID(ctx, provider.NewProviderID(input.ProviderID))
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("OIDC provider already exists for this provider")
	}

	scopes := make([]oidc.Scope, len(input.Scopes))
	for i, scope := range input.Scopes {
		scopes[i] = oidc.NewScope(scope)
	}

	oidcProvider := oidc.NewOIDCProvider(
		oidc.NewIssuerURL(input.IssuerURL),
		oidc.NewClientID(input.ClientID),
		oidc.NewClientSecret(input.ClientSecret),
		oidc.NewRedirectURI(input.RedirectURI),
		scopes,
		provider.NewProviderID(input.ProviderID),
	)

	if err := s.oidcProviderRepo.Create(ctx, oidcProvider); err != nil {
		return nil, err
	}

	return &CreateOIDCProviderResult{
		ProviderID: input.ProviderID,
	}, nil
}
