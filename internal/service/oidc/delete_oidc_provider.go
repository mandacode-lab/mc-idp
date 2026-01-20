package oidc

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) DeleteOIDCProvider(ctx context.Context, input service.DeleteOIDCProviderCmd) (*service.DeleteOIDCProviderResult, error) {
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

	if err := s.oidcProviderRepo.Delete(ctx, provider.NewProviderID(input.ProviderID)); err != nil {
		return nil, err
	}

	return &service.DeleteOIDCProviderResult{
		Success: true,
	}, nil
}
