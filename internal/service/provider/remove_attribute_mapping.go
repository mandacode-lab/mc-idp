package provider

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) RemoveAttributeMapping(ctx context.Context, input service.RemoveAttributeMappingCmd) (*service.RemoveAttributeMappingResult, error) {
	// Verify mapping exists
	mapping, err := s.providerAttrRepo.FindByProviderIDAndAttributeID(ctx, input.ProviderID, input.AttributeID)
	if err != nil {
		return nil, err
	}
	if mapping == nil {
		return nil, errors.New("provider attribute mapping not found")
	}

	if err := s.providerAttrRepo.Delete(ctx, input.ProviderID, input.AttributeID); err != nil {
		return nil, err
	}

	return &service.RemoveAttributeMappingResult{
		Success: true,
	}, nil
}
