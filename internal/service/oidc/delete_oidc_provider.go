package oidc

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) DeleteOIDCProvider(ctx context.Context, input service.DeleteOIDCProviderCmd) (*service.DeleteOIDCProviderResult, error) {
	oidcProvider, err := s.oidcProviderRepo.FindByProviderID(ctx, input.ProviderID)
	if err != nil {
		return nil, err
	}

	if oidcProvider == nil {
		return nil, errors.New("OIDC provider not found")
	}

	if err := s.oidcProviderRepo.Delete(ctx, input.ProviderID); err != nil {
		return nil, err
	}

	return &service.DeleteOIDCProviderResult{
		Success: true,
	}, nil
}
