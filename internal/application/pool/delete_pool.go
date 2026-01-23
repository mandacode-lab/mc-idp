package pool

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type DeletePoolCmd struct {
	PoolID pool.PoolID
}

type DeletePoolService interface {
	Execute(ctx context.Context, cmd DeletePoolCmd) error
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

func (s *deletePoolService) Execute(ctx context.Context, cmd DeletePoolCmd) error {
	// Find pool by public ID to get internal ID
	p, err := s.poolRepo.FindByPoolID(ctx, cmd.PoolID)
	if err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to find pool", err)
	}
	if p == nil {
		return merr.New(merr.ErrNotFound, "pool not found", nil)
	}

	if err := s.poolRepo.Delete(ctx, p.InternalID()); err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to delete pool", err)
	}

	return nil
}
