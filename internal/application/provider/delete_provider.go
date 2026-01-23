package provider

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type DeleteProviderCmd struct {
	ProviderID provider.ProviderID
}

type DeleteProviderService interface {
	Execute(ctx context.Context, cmd DeleteProviderCmd) error
}

type deleteProviderService struct {
	providerRepo repo.ProviderRepository
}

func NewDeleteProviderService(providerRepo repo.ProviderRepository) DeleteProviderService {
	return &deleteProviderService{
		providerRepo: providerRepo,
	}
}

var _ DeleteProviderService = (*deleteProviderService)(nil)

func (s *deleteProviderService) Execute(ctx context.Context, cmd DeleteProviderCmd) error {
	// Find provider by public ID to get internal ID
	p, err := s.providerRepo.FindByProviderID(ctx, cmd.ProviderID)
	if err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to find provider", err)
	}
	if p == nil {
		return merr.New(merr.ErrNotFound, "provider not found", nil)
	}

	if err := s.providerRepo.Delete(ctx, p.InternalID()); err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to delete provider", err)
	}

	return nil
}
