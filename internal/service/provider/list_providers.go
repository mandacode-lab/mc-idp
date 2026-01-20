package provider

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) ListProviders(ctx context.Context, input service.ListProvidersCmd) (*service.ListProvidersResult, error) {
	providers, err := s.providerRepo.List(ctx)
	if err != nil {
		return nil, err
	}

	return &service.ListProvidersResult{
		Providers: providers,
	}, nil
}
