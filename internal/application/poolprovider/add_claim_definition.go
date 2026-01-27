package poolprovider

import (
	"context"
	"time"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/poolprovider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type AddClaimDefinitionCmd struct {
	PoolID      pool.PoolID
	ProviderID  provider.ProviderID
	ClaimKey    poolprovider.ClaimKey
	ClaimTarget poolprovider.ClaimTarget
	ClaimFormat poolprovider.ClaimFormat
	Required    bool
}

type AddClaimDefinitionResult struct {
	PoolProvider PoolProviderView
}

type AddClaimDefinitionService interface {
	Execute(ctx context.Context, cmd AddClaimDefinitionCmd) (*AddClaimDefinitionResult, error)
}

type addClaimDefinitionService struct {
	poolRepo         repo.PoolRepository
	providerRepo     repo.ProviderRepository
	poolProviderRepo repo.PoolProviderRepository
}

func NewAddClaimDefinitionService(
	poolRepo repo.PoolRepository,
	providerRepo repo.ProviderRepository,
	poolProviderRepo repo.PoolProviderRepository,
) AddClaimDefinitionService {
	return &addClaimDefinitionService{
		poolRepo:         poolRepo,
		providerRepo:     providerRepo,
		poolProviderRepo: poolProviderRepo,
	}
}

var _ AddClaimDefinitionService = (*addClaimDefinitionService)(nil)

func (s *addClaimDefinitionService) Execute(ctx context.Context, cmd AddClaimDefinitionCmd) (*AddClaimDefinitionResult, error) {
	// Find existing pool provider using public IDs directly
	pp, err := s.poolProviderRepo.FindByPoolAndProvider(ctx, cmd.PoolID, cmd.ProviderID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find pool provider", err)
	}
	if pp == nil {
		return nil, merr.New(merr.ErrNotFound, "pool provider not found", nil)
	}

	// Create claim definition
	claimDef := poolprovider.NewClaimDefinition(
		cmd.ClaimKey,
		cmd.ClaimTarget,
		cmd.ClaimFormat,
		time.Now(),
		time.Now(),
	)

	// Add claim definition
	pp.AddClaimDefinition(claimDef)

	// Save changes
	if err := s.poolProviderRepo.Update(ctx, pp); err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to update pool provider", err)
	}

	return &AddClaimDefinitionResult{
		PoolProvider: NewPoolProviderView(pp, cmd.PoolID, cmd.ProviderID),
	}, nil
}
