package provider

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type GetProviderInput struct {
	ProviderID string
}

type GetProviderResult struct {
	Provider *provider.Provider
}

func (s *service) GetProvider(ctx context.Context, input GetProviderInput) (*GetProviderResult, error) {
	if input.ProviderID == "" {
		return nil, errors.New("provider ID is required")
	}

	p, err := s.providerRepo.FindByID(ctx, provider.NewProviderID(input.ProviderID))
	if err != nil {
		return nil, err
	}

	if p == nil {
		return nil, errors.New("provider not found")
	}

	return &GetProviderResult{
		Provider: p,
	}, nil
}
