package provider

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type ListProvidersCmd struct {
	ProviderType *provider.AuthProviderType
	NameContains *string
	Enabled      *bool
	Limit        int
	Offset       int
}

type ListProvidersResult struct {
	Providers []ProviderView
}

type ListProvidersService interface {
	Execute(ctx context.Context, cmd ListProvidersCmd) (*ListProvidersResult, error)
}

type listProvidersService struct {
	providerRepo repo.ProviderRepository
}

func NewListProvidersService(providerRepo repo.ProviderRepository) ListProvidersService {
	return &listProvidersService{
		providerRepo: providerRepo,
	}
}

var _ ListProvidersService = (*listProvidersService)(nil)

func (s *listProvidersService) Execute(ctx context.Context, cmd ListProvidersCmd) (*ListProvidersResult, error) {
	providers, err := s.providerRepo.List(ctx, repo.ListOptions{
		Limit:  cmd.Limit,
		Offset: cmd.Offset,
	}, &repo.ProviderRepositoryListFilter{
		ProviderType: cmd.ProviderType,
		NameContains: cmd.NameContains,
		Enabled:      cmd.Enabled,
	})
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to list providers", err)
	}

	return &ListProvidersResult{
		Providers: NewProviderSliceFromDomain(providers),
	}, nil
}
