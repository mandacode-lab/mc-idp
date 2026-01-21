package provider

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type GetProviderCmd struct {
	ProviderID provider.ProviderID
}

type GetProviderResult struct {
	Provider ProviderView
}

type GetProviderService interface {
	Execute(ctx context.Context, cmd GetProviderCmd) (*GetProviderResult, error)
}

type getProviderService struct {
	providerRepo repo.ProviderRepository
}

func NewGetProviderService(providerRepo repo.ProviderRepository) GetProviderService {
	return &getProviderService{
		providerRepo: providerRepo,
	}
}

var _ GetProviderService = (*getProviderService)(nil)

func (s *getProviderService) Execute(ctx context.Context, cmd GetProviderCmd) (*GetProviderResult, error) {
	p, err := s.providerRepo.FindByID(ctx, cmd.ProviderID)
	if err != nil {
		return nil, err
	}

	if p == nil {
		return nil, err
	}

	return &GetProviderResult{
		Provider: NewProviderFromDomain(p),
	}, nil
}
