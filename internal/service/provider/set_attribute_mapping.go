package provider

import (
	"context"
	"errors"

	providerdomain "github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) SetAttributeMapping(ctx context.Context, input service.SetAttributeMappingCmd) (*service.SetAttributeMappingResult, error) {
	if input.ProviderAttrName == "" {
		return nil, errors.New("provider attribute name is required")
	}

	// Verify provider exists
	p, err := s.providerRepo.FindByID(ctx, input.ProviderID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errors.New("provider not found")
	}

	// Verify attribute exists
	attribute, err := s.attrRepo.FindByID(ctx, input.AttributeID)
	if err != nil {
		return nil, err
	}
	if attribute == nil {
		return nil, errors.New("attribute not found")
	}

	// Check if mapping already exists
	existing, err := s.providerAttrRepo.FindByProviderIDAndAttributeID(ctx, input.ProviderID, input.AttributeID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		// Update existing
		updatedMapping := providerdomain.NewProviderAttributeMapping(
			input.ProviderID,
			input.AttributeID,
			input.ProviderAttrName,
		)

		if err := s.providerAttrRepo.Update(ctx, updatedMapping); err != nil {
			return nil, err
		}
	} else {
		// Create new
		mapping := providerdomain.NewProviderAttributeMapping(
			input.ProviderID,
			input.AttributeID,
			input.ProviderAttrName,
		)

		if err := s.providerAttrRepo.Create(ctx, mapping); err != nil {
			return nil, err
		}
	}

	return &service.SetAttributeMappingResult{
		Success: true,
	}, nil
}
