package provider

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type UpdateProviderCmd struct {
	ProviderID provider.ProviderID
	Name       *provider.ProviderName
	Enabled    *bool
}

type UpdateProviderResult struct {
	Provider ProviderView
}

type UpdateProviderService interface {
	Execute(ctx context.Context, cmd UpdateProviderCmd) (*UpdateProviderResult, error)
}

type updateProviderService struct {
	providerRepo repo.ProviderRepository
}

func NewUpdateProviderService(providerRepo repo.ProviderRepository) UpdateProviderService {
	return &updateProviderService{
		providerRepo: providerRepo,
	}
}

var _ UpdateProviderService = (*updateProviderService)(nil)

func (s *updateProviderService) Execute(ctx context.Context, cmd UpdateProviderCmd) (*UpdateProviderResult, error) {
	p, err := s.providerRepo.FindByID(ctx, cmd.ProviderID)
	if err != nil {
		return nil, err
	}

	if p == nil {
		return nil, err
	}

	// TODO: Implement update logic when domain provides update methods
	// For now, we return the existing provider

	return &UpdateProviderResult{
		Provider: NewProviderFromDomain(p),
	}, nil
}
