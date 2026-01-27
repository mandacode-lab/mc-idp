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

func (s *deleteProviderFromPoolService) Execute(ctx context.Context, cmd DeleteProviderFromPoolCmd) error {
	// Delete pool provider
	if err := s.poolProviderRepo.Delete(ctx, cmd.PoolID, cmd.ProviderID); err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to delete pool provider", err)
	}

	return nil
}
