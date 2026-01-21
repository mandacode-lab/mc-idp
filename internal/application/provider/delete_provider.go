package provider

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type DeleteProviderCmd struct {
	ProviderID provider.ProviderID
}

type DeleteProviderResult struct {
	Success bool
}

type DeleteProviderService interface {
	Execute(ctx context.Context, cmd DeleteProviderCmd) (*DeleteProviderResult, error)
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

func (s *deleteProviderService) Execute(ctx context.Context, cmd DeleteProviderCmd) (*DeleteProviderResult, error) {
	if err := s.providerRepo.Delete(ctx, cmd.ProviderID); err != nil {
		return nil, err
	}

	return &DeleteProviderResult{
		Success: true,
	}, nil
}
