package provider

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type ListProvidersInput struct{}

type ListProvidersResult struct {
	Providers []*provider.Provider
}

func (s *service) ListProviders(ctx context.Context, input ListProvidersInput) (*ListProvidersResult, error) {
	providers, err := s.providerRepo.List(ctx)
	if err != nil {
		return nil, err
	}

	return &ListProvidersResult{
		Providers: providers,
	}, nil
}
