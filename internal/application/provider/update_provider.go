package provider

import (
	"context"

	"github.com/go-mandacode/merr"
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
	p, err := s.providerRepo.FindByProviderID(ctx, cmd.ProviderID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find provider", err)
	}

	if p == nil {
		return nil, merr.New(merr.ErrNotFound, "provider not found", nil)
	}

	// Update name if provided
	if cmd.Name != nil {
		p.UpdateName(*cmd.Name)
	}

	// Update enabled if provided
	if cmd.Enabled != nil {
		p.UpdateEnabled(*cmd.Enabled)
	}

	// Persist changes
	if err := s.providerRepo.Update(ctx, p); err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to update provider", err)
	}

	return &UpdateProviderResult{
		Provider: NewProviderFromDomain(p),
	}, nil
}
