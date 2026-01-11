package provider

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type GetAttributeMappingsInput struct {
	ProviderID string
}

type GetAttributeMappingsResult struct {
	AttributeMappings []*provider.ProviderAttributeMapping
}

func (s *service) GetAttributeMappings(ctx context.Context, input GetAttributeMappingsInput) (*GetAttributeMappingsResult, error) {
	if input.ProviderID == "" {
		return nil, errors.New("provider ID is required")
	}

	// Verify provider exists
	p, err := s.providerRepo.FindByID(ctx, provider.NewProviderID(input.ProviderID))
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errors.New("provider not found")
	}

	mappings, err := s.providerAttrRepo.FindByProviderID(ctx, provider.NewProviderID(input.ProviderID))
	if err != nil {
		return nil, err
	}

	return &GetAttributeMappingsResult{
		AttributeMappings: mappings,
	}, nil
}
