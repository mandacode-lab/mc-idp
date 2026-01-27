package poolprovider

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type DeleteProviderFromPoolCmd struct {
	PoolID     pool.PoolID
	ProviderID provider.ProviderID
}

type DeleteProviderFromPoolService interface {
	Execute(ctx context.Context, cmd DeleteProviderFromPoolCmd) error
}

type deleteProviderFromPoolService struct {
	poolRepo         repo.PoolRepository
	poolProviderRepo repo.PoolProviderRepository
	providerRepo     repo.ProviderRepository
}

func NewDeleteProviderFromPoolService(
	poolRepo repo.PoolRepository,
	poolProviderRepo repo.PoolProviderRepository,
	providerRepo repo.ProviderRepository,
) DeleteProviderFromPoolService {
	return &deleteProviderFromPoolService{
		poolRepo:         poolRepo,
		poolProviderRepo: poolProviderRepo,
		providerRepo:     providerRepo,
	}
}

var _ DeleteProviderFromPoolService = (*deleteProviderFromPoolService)(nil)

func (s *deleteProviderFromPoolService) Execute(ctx context.Context, cmd DeleteProviderFromPoolCmd) error {
	// Find pool and provider by public IDs to get internal IDs
	poolEntity, err := s.poolRepo.FindByPoolID(ctx, cmd.PoolID)
	if err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to find pool", err)
	}
	if poolEntity == nil {
		return merr.New(merr.ErrNotFound, "pool not found", nil)
	}

	providerEntity, err := s.providerRepo.FindByProviderID(ctx, cmd.ProviderID)
	if err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to find provider", err)
	}
	if providerEntity == nil {
		return merr.New(merr.ErrNotFound, "provider not found", nil)
	}

	// Delete pool provider
	if err := s.poolProviderRepo.Delete(ctx, *poolEntity.ID(), *providerEntity.ID()); err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to delete pool provider", err)
	}

	return nil
}
