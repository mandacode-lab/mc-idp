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
	if err := s.providerRepo.Delete(ctx, cmd.ProviderID); err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to delete provider", err)
	}
	return nil
}
