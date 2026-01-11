package pool

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type GetPoolInput struct {
	PoolID string
}

type GetPoolResult struct {
	Pool *pool.Pool
}

func (s *service) GetPool(ctx context.Context, input GetPoolInput) (*GetPoolResult, error) {
	if input.PoolID == "" {
		return nil, errors.New("pool ID is required")
	}

	p, err := s.poolRepo.FindByID(ctx, pool.NewPoolID(input.PoolID))
	if err != nil {
		return nil, err
	}

	if p == nil {
		return nil, errors.New("pool not found")
	}

	return &GetPoolResult{
		Pool: p,
	}, nil
}
