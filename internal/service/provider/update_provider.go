package provider

import (
	"context"
	"errors"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) UpdateProvider(ctx context.Context, input service.UpdateProviderCmd) (*service.UpdateProviderResult, error) {
	p, err := s.providerRepo.FindByID(ctx, input.ProviderID)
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
		// Check if new name already exists
		existing, err := s.providerRepo.FindByName(ctx, *input.Name)
		if err != nil {
			return nil, err
		}
		if existing != nil {
			return nil, errors.New("provider name already exists")
		}

		name = *input.Name
	}

	if input.ProviderType != nil {
		if *input.ProviderType != provider.AuthProviderTypeOIDC {
			return nil, errors.New("invalid provider type")
		}

		providerType = *input.ProviderType
	}

	if input.Enabled != nil {
		enabled = *input.Enabled
	}

	updatedProvider := provider.NewProvider(
		input.ProviderID,
		name,
		providerType,
		enabled,
		p.CreatedAt(),
		time.Now(),
	)

	if err := s.providerRepo.Update(ctx, updatedProvider); err != nil {
		return nil, err
	}

	return &service.UpdateProviderResult{
		Provider: updatedProvider,
	}, nil
}
