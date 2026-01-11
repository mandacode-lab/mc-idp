package pool

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type DeletePoolInput struct {
	PoolID string
}

type DeletePoolResult struct {
	Success bool
}

func (s *service) DeletePool(ctx context.Context, input DeletePoolInput) (*DeletePoolResult, error) {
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

	// Delete all pool attributes first
	poolID := pool.NewPoolID(input.PoolID)
	if err := s.poolAttrRepo.DeleteByPoolID(ctx, poolID); err != nil {
		return nil, err
	}

	if err := s.poolRepo.Delete(ctx, poolID); err != nil {
		return nil, err
	}

	return &DeletePoolResult{
		Success: true,
	}, nil
}
