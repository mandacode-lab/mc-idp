package provider

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) DeleteProvider(ctx context.Context, input service.DeleteProviderCmd) (*service.DeleteProviderResult, error) {
	p, err := s.providerRepo.FindByID(ctx, input.ProviderID)
	if err != nil {
		return nil, err
	}

	if p == nil {
		return nil, errors.New("provider not found")
	}

	// Delete all provider attribute mappings first
	if err := s.providerAttrRepo.DeleteByProviderID(ctx, input.ProviderID); err != nil {
		return nil, err
	}

	if err := s.providerRepo.Delete(ctx, input.ProviderID); err != nil {
		return nil, err
	}

	return &service.DeleteProviderResult{
		Success: true,
	}, nil
}
