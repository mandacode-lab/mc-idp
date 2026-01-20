package oidc

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) GetOIDCProvider(ctx context.Context, input service.GetOIDCProviderCmd) (*service.GetOIDCProviderResult, error) {
	oidcProvider, err := s.oidcProviderRepo.FindByProviderID(ctx, input.ProviderID)
	if err != nil {
		return nil, err
	}

	if oidcProvider == nil {
		return nil, errors.New("OIDC provider not found")
	}

	return &service.GetOIDCProviderResult{
		OIDCProvider: oidcProvider,
	}, nil
}
