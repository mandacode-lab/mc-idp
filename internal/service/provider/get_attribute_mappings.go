package provider

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) GetAttributeMappings(ctx context.Context, input service.GetAttributeMappingsCmd) (*service.GetAttributeMappingsResult, error) {
	// Verify provider exists
	p, err := s.providerRepo.FindByID(ctx, input.ProviderID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errors.New("provider not found")
	}

	mappings, err := s.providerAttrRepo.FindByProviderID(ctx, input.ProviderID)
	if err != nil {
		return nil, err
	}

	return &service.GetAttributeMappingsResult{
		AttributeMappings: mappings,
	}, nil
}
