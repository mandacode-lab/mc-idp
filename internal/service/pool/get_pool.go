package pool

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// GetPool implements [service.PoolService].
func (s *Service) GetPool(ctx context.Context, input service.GetPoolCmd) (*service.GetPoolResult, error) {
	p, err := s.poolRepo.FindByID(ctx, input.PoolID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find pool", err)
	}

	if p == nil {
		return nil, merr.New(merr.ErrNotFound, "pool not found", nil)
	}

	return &service.GetPoolResult{
		Pool: p,
	}, nil
}
