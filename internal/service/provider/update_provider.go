package provider

import (
	"context"
	"errors"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type UpdateProviderInput struct {
	ProviderID   string
	Name         *string
	ProviderType *string
	Enabled      *bool
}

type UpdateProviderResult struct {
	Provider *provider.Provider
}

func (s *service) UpdateProvider(ctx context.Context, input UpdateProviderInput) (*UpdateProviderResult, error) {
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

	// Provider doesn't have update methods, so we need to recreate
	name := p.Name()
	providerType := p.Provider()
	enabled := p.Enabled()

	if input.Name != nil {
		if *input.Name == "" {
			return nil, errors.New("provider name cannot be empty")
		}

		// Check if new name already exists
		existing, err := s.providerRepo.FindByName(ctx, provider.NewProviderName(*input.Name))
		if err != nil {
			return nil, err
		}
		if existing != nil {
			return nil, errors.New("provider name already exists")
		}

		name = provider.NewProviderName(*input.Name)
	}

	if input.ProviderType != nil {
		if *input.ProviderType == "" {
			return nil, errors.New("provider type cannot be empty")
		}

		if *input.ProviderType != string(provider.AuthProviderTypeOIDC) {
			return nil, errors.New("invalid provider type")
		}

		providerType = provider.AuthProviderType(*input.ProviderType)
	}

	if input.Enabled != nil {
		enabled = *input.Enabled
	}

	updatedProvider := provider.NewProvider(
		provider.NewProviderID(input.ProviderID),
		name,
		providerType,
		enabled,
		p.CreatedAt(),
		time.Now(),
	)

	if err := s.providerRepo.Update(ctx, updatedProvider); err != nil {
		return nil, err
	}

	return &UpdateProviderResult{
		Provider: updatedProvider,
	}, nil
}
