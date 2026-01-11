package provider

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type SetAttributeMappingInput struct {
	ProviderID       string
	AttributeID      string
	ProviderAttrName string
}

type SetAttributeMappingResult struct {
	Success bool
}

func (s *service) SetAttributeMapping(ctx context.Context, input SetAttributeMappingInput) (*SetAttributeMappingResult, error) {
	if input.ProviderID == "" {
		return nil, errors.New("provider ID is required")
	}

	if input.AttributeID == "" {
		return nil, errors.New("attribute ID is required")
	}

	if input.ProviderAttrName == "" {
		return nil, errors.New("provider attribute name is required")
	}

	// Verify provider exists
	p, err := s.providerRepo.FindByID(ctx, provider.NewProviderID(input.ProviderID))
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errors.New("provider not found")
	}

	// Verify attribute exists
	attribute, err := s.attrRepo.FindByID(ctx, attr.NewAttributeID(input.AttributeID))
	if err != nil {
		return nil, err
	}
	if attribute == nil {
		return nil, errors.New("attribute not found")
	}

	// Check if mapping already exists
	existing, err := s.providerAttrRepo.FindByProviderIDAndAttributeID(ctx, provider.NewProviderID(input.ProviderID), attr.NewAttributeID(input.AttributeID))
	if err != nil {
		return nil, err
	}
	if existing != nil {
		// Update existing
		updatedMapping := provider.NewProviderAttributeMapping(
			provider.NewProviderID(input.ProviderID),
			attr.NewAttributeID(input.AttributeID),
			input.ProviderAttrName,
		)

		if err := s.providerAttrRepo.Update(ctx, updatedMapping); err != nil {
			return nil, err
		}
	} else {
		// Create new
		mapping := provider.NewProviderAttributeMapping(
			provider.NewProviderID(input.ProviderID),
			attr.NewAttributeID(input.AttributeID),
			input.ProviderAttrName,
		)

		if err := s.providerAttrRepo.Create(ctx, mapping); err != nil {
			return nil, err
		}
	}

	return &SetAttributeMappingResult{
		Success: true,
	}, nil
}
