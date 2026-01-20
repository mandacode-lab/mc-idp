package oidc

import (
	"context"
	"time"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// CreateOIDCProvider implements [service.OIDCProviderService].
func (s *Service) CreateOIDCProvider(ctx context.Context, input service.CreateOIDCProviderCmd) (*service.CreateOIDCProviderResult, error) {
	providerIDStr, err := s.randGen.GenerateUUID()
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to generate provider ID", err)
	}

	now := time.Now()
	providerID := provider.ProviderID(providerIDStr)

	oidcProvider := provider.NewOIDCProvider(
		input.IssuerURL,
		input.ClientID,
		input.ClientSecret,
		input.RedirectURI,
		input.Scopes,
		providerID,
	)

	newProvider := provider.NewProvider(
		providerID,
		input.Name,
		provider.AuthProviderTypeOIDC,
		true, // Enabled by default
		oidcProvider,
		now,
		now,
	)

	if err := s.providerRepo.Create(ctx, newProvider); err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to create OIDC provider", err)
	}

	return &service.CreateOIDCProviderResult{
		ProviderID: providerID,
	}, nil
}
