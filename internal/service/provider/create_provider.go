package provider

import (
	"context"
	"errors"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) CreateProvider(ctx context.Context, input service.CreateProviderCmd) (*service.CreateProviderResult, error) {
	if input.Name == "" {
		return nil, errors.New("provider name is required")
	}

	if input.ProviderType == "" {
		return nil, errors.New("provider type is required")
	}

	// Validate provider type
	if input.ProviderType != string(provider.AuthProviderTypeOIDC) {
		return nil, errors.New("invalid provider type")
	}

	// Check if provider name already exists
	existing, err := s.providerRepo.FindByName(ctx, provider.NewProviderName(input.Name))
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("provider name already exists")
	}

	now := time.Now()

	id, err := s.randGen.GenerateUUID()
	if err != nil {
		return nil, err
	}
	providerID := provider.NewProviderID(id)

	p := provider.NewProvider(
		providerID,
		provider.NewProviderName(input.Name),
		provider.AuthProviderType(input.ProviderType),
		input.Enabled,
		now,
		now,
	)

	if err := s.providerRepo.Create(ctx, p); err != nil {
		return nil, err
	}

	return &service.CreateProviderResult{
		ProviderID: providerID.String(),
	}, nil
}
