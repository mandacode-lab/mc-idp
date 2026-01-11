package pool

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type GetPoolAttributesInput struct {
	PoolID string
}

type GetPoolAttributesResult struct {
	PoolAttributes []*pool.PoolAttribute
}

func (s *service) GetPoolAttributes(ctx context.Context, input GetPoolAttributesInput) (*GetPoolAttributesResult, error) {
	if input.PoolID == "" {
		return nil, errors.New("pool ID is required")
	}

	// Verify pool exists
	p, err := s.poolRepo.FindByID(ctx, pool.NewPoolID(input.PoolID))
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errors.New("pool not found")
	}

	poolAttrs, err := s.poolAttrRepo.FindByPoolID(ctx, pool.NewPoolID(input.PoolID))
	if err != nil {
		return nil, err
	}

	return &GetPoolAttributesResult{
		PoolAttributes: poolAttrs,
	}, nil
}
