package oidc

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type DeleteOIDCProviderCmd struct {
	ProviderID provider.ProviderID
}

type DeleteOIDCProviderService interface {
	Execute(ctx context.Context, cmd DeleteOIDCProviderCmd) error
}

type deleteOIDCProviderService struct {
	providerRepo repo.ProviderRepository
}

func NewDeleteOIDCProviderService(providerRepo repo.ProviderRepository) DeleteOIDCProviderService {
	return &deleteOIDCProviderService{
		providerRepo: providerRepo,
	}
}

var _ DeleteOIDCProviderService = (*deleteOIDCProviderService)(nil)

func (s *deleteOIDCProviderService) Execute(ctx context.Context, cmd DeleteOIDCProviderCmd) error {
	// Find provider by public ID to get internal ID
	provider, err := s.providerRepo.FindByProviderID(ctx, cmd.ProviderID)
	if err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to find provider", err)
	}
	if provider == nil {
		return merr.New(merr.ErrNotFound, "provider not found", nil)
	}

	if err := s.providerRepo.Delete(ctx, provider.InternalID()); err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to delete provider", err)
	}
	return nil
}
