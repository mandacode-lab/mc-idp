package pool

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type DeletePoolCmd struct {
	PoolID pool.PoolID
}

type DeletePoolResult struct {
	Success bool
}

type DeletePoolService interface {
	Execute(ctx context.Context, cmd DeletePoolCmd) (*DeletePoolResult, error)
}

type deletePoolService struct {
	poolRepo repo.PoolRepository
}

func NewDeletePoolService(poolRepo repo.PoolRepository) DeletePoolService {
	return &deletePoolService{
		poolRepo: poolRepo,
	}
}

var _ DeletePoolService = (*deletePoolService)(nil)

func (s *deletePoolService) Execute(ctx context.Context, cmd DeletePoolCmd) (*DeletePoolResult, error) {
	if err := s.poolRepo.Delete(ctx, cmd.PoolID); err != nil {
		return nil, err
	}

	return &DeletePoolResult{
		Success: true,
	}, nil
}
