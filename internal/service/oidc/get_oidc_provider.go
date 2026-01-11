package oidc

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider/oidc"
)

type GetOIDCProviderInput struct {
	ProviderID string
}

type GetOIDCProviderResult struct {
	OIDCProvider *oidc.OIDCProvider
}

func (s *service) GetOIDCProvider(ctx context.Context, input GetOIDCProviderInput) (*GetOIDCProviderResult, error) {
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

	return &GetOIDCProviderResult{
		OIDCProvider: oidcProvider,
	}, nil
}
