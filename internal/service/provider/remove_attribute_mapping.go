package provider

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) RemoveAttributeMapping(ctx context.Context, input service.RemoveAttributeMappingCmd) (*service.RemoveAttributeMappingResult, error) {
	if input.ProviderID == "" {
		return nil, errors.New("provider ID is required")
	}

	if input.AttributeID == "" {
		return nil, errors.New("attribute ID is required")
	}

	// Verify mapping exists
	mapping, err := s.providerAttrRepo.FindByProviderIDAndAttributeID(ctx, provider.NewProviderID(input.ProviderID), attr.NewAttributeID(input.AttributeID))
	if err != nil {
		return nil, err
	}
	if mapping == nil {
		return nil, errors.New("provider attribute mapping not found")
	}

	if err := s.providerAttrRepo.Delete(ctx, provider.NewProviderID(input.ProviderID), attr.NewAttributeID(input.AttributeID)); err != nil {
		return nil, err
	}

	return &service.RemoveAttributeMappingResult{
		Success: true,
	}, nil
}
