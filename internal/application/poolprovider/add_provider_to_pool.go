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

type AddProviderToPoolCmd struct {
	PoolID     pool.PoolID
	ProviderID provider.ProviderID
	Enabled    bool
}

type AddProviderToPoolResult struct {
	PoolProvider PoolProviderView
}

type AddProviderToPoolService interface {
	Execute(ctx context.Context, cmd AddProviderToPoolCmd) (*AddProviderToPoolResult, error)
}

type addProviderToPoolService struct {
	poolRepo         repo.PoolRepository
	poolProviderRepo repo.PoolProviderRepository
	providerRepo     repo.ProviderRepository
}

func NewAddProviderToPoolService(
	poolRepo repo.PoolRepository,
	poolProviderRepo repo.PoolProviderRepository,
	providerRepo repo.ProviderRepository,
) AddProviderToPoolService {
	return &addProviderToPoolService{
		poolRepo:         poolRepo,
		poolProviderRepo: poolProviderRepo,
		providerRepo:     providerRepo,
	}
}

var _ AddProviderToPoolService = (*addProviderToPoolService)(nil)

func (s *addProviderToPoolService) Execute(ctx context.Context, cmd AddProviderToPoolCmd) (*AddProviderToPoolResult, error) {
	// Check for existing pool provider using public IDs
	existing, err := s.poolProviderRepo.FindByPoolAndProvider(ctx, cmd.PoolID, cmd.ProviderID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find pool provider", err)
	}
	if existing != nil {
		return nil, merr.New(merr.ErrConflict, "pool-provider already exists", nil)
	}

	// Find pool and provider to get internal IDs for creation
	poolEntity, err := s.poolRepo.FindByPoolID(ctx, cmd.PoolID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find pool", err)
	}
	if poolEntity == nil {
		return nil, merr.New(merr.ErrNotFound, "pool not found", nil)
	}

	providerEntity, err := s.providerRepo.FindByProviderID(ctx, cmd.ProviderID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find provider", err)
	}
	if providerEntity == nil {
		return nil, merr.New(merr.ErrNotFound, "provider not found", nil)
	}

	now := time.Now()
	newPoolProvider := poolprovider.NewPoolProvider(
		*poolEntity.ID(),
		*providerEntity.ID(),
		cmd.Enabled,
		make(map[poolprovider.ClaimKey]*poolprovider.ClaimDefinition),
		now,
		now,
	)

	if err := s.poolProviderRepo.Create(ctx, newPoolProvider); err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to create pool provider", err)
	}

	return &AddProviderToPoolResult{
		PoolProvider: NewPoolProviderView(newPoolProvider, cmd.PoolID, cmd.ProviderID),
	}, nil
}
