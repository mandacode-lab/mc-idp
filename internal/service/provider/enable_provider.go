package provider

import (
	"context"
	"errors"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) EnableProvider(ctx context.Context, input service.EnableProviderCmd) (*service.EnableProviderResult, error) {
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

	if p.Enabled() {
		return &service.EnableProviderResult{
			Provider: p,
		}, nil
	}

	updatedProvider := provider.NewProvider(
		p.ID(),
		p.Name(),
		p.Provider(),
		true,
		p.CreatedAt(),
		time.Now(),
	)

	if err := s.providerRepo.Update(ctx, updatedProvider); err != nil {
		return nil, err
	}

	return &service.EnableProviderResult{
		Provider: updatedProvider,
	}, nil
}
