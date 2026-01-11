package provider

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type DeleteProviderInput struct {
	ProviderID string
}

type DeleteProviderResult struct {
	Success bool
}

func (s *service) DeleteProvider(ctx context.Context, input DeleteProviderInput) (*DeleteProviderResult, error) {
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

	// Delete all provider attribute mappings first
	providerID := provider.NewProviderID(input.ProviderID)
	if err := s.providerAttrRepo.DeleteByProviderID(ctx, providerID); err != nil {
		return nil, err
	}

	if err := s.providerRepo.Delete(ctx, providerID); err != nil {
		return nil, err
	}

	return &DeleteProviderResult{
		Success: true,
	}, nil
}
