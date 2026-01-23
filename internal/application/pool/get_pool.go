package pool

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type GetPoolCmd struct {
	PoolID pool.PoolID
}

type GetPoolResult struct {
	Pool PoolView
}

type GetPoolService interface {
	Execute(ctx context.Context, cmd GetPoolCmd) (*GetPoolResult, error)
}

type getPoolService struct {
	poolRepo repo.PoolRepository
}

func NewGetPoolService(poolRepo repo.PoolRepository) GetPoolService {
	return &getPoolService{
		poolRepo: poolRepo,
	}
}

var _ GetPoolService = (*getPoolService)(nil)

func (s *getPoolService) Execute(ctx context.Context, cmd GetPoolCmd) (*GetPoolResult, error) {
	p, err := s.poolRepo.FindByPoolID(ctx, cmd.PoolID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find pool", err)
	}

	if p == nil {
		return nil, merr.New(merr.ErrNotFound, "pool not found", nil)
	}

	return &GetPoolResult{
		Pool: NewPoolFromDomain(p),
	}, nil
}
