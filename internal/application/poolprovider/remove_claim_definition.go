package poolprovider

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/poolprovider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type RemoveClaimDefinitionCmd struct {
	PoolID     pool.PoolID
	ProviderID provider.ProviderID
	ClaimKey   poolprovider.ClaimKey
}

type RemoveClaimDefinitionResult struct {
	PoolProvider PoolProviderView
}

type RemoveClaimDefinitionService interface {
	Execute(ctx context.Context, cmd RemoveClaimDefinitionCmd) (*RemoveClaimDefinitionResult, error)
}

type removeClaimDefinitionService struct {
	poolRepo         repo.PoolRepository
	providerRepo     repo.ProviderRepository
	poolProviderRepo repo.PoolProviderRepository
}

func NewRemoveClaimDefinitionService(
	poolRepo repo.PoolRepository,
	providerRepo repo.ProviderRepository,
	poolProviderRepo repo.PoolProviderRepository,
) RemoveClaimDefinitionService {
	return &removeClaimDefinitionService{
		poolRepo:         poolRepo,
		providerRepo:     providerRepo,
		poolProviderRepo: poolProviderRepo,
	}
}

var _ RemoveClaimDefinitionService = (*removeClaimDefinitionService)(nil)

func (s *removeClaimDefinitionService) Execute(ctx context.Context, cmd RemoveClaimDefinitionCmd) (*RemoveClaimDefinitionResult, error) {
	// Find existing pool provider using public IDs directly
	pp, err := s.poolProviderRepo.FindByPoolAndProvider(ctx, cmd.PoolID, cmd.ProviderID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find pool provider", err)
	}
	if pp == nil {
		return nil, merr.New(merr.ErrNotFound, "pool provider not found", nil)
	}

	// Remove claim definition
	pp.RemoveClaimDefinition(cmd.ClaimKey)

	// Save changes
	if err := s.poolProviderRepo.Update(ctx, pp); err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to update pool provider", err)
	}

	return &RemoveClaimDefinitionResult{
		PoolProvider: NewPoolProviderView(pp, cmd.PoolID, cmd.ProviderID),
	}, nil
}
