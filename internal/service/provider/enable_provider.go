package provider

import (
	"context"
	"errors"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type EnableProviderInput struct {
	ProviderID string
}

type EnableProviderResult struct {
	Provider *provider.Provider
}

func (s *service) EnableProvider(ctx context.Context, input EnableProviderInput) (*EnableProviderResult, error) {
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
		return &EnableProviderResult{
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

	return &EnableProviderResult{
		Provider: updatedProvider,
	}, nil
}
