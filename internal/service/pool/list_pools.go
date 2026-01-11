package pool

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type ListPoolsInput struct{}

type ListPoolsResult struct {
	Pools []*pool.Pool
}

func (s *service) ListPools(ctx context.Context, input ListPoolsInput) (*ListPoolsResult, error) {
	pools, err := s.poolRepo.List(ctx)
	if err != nil {
		return nil, err
	}

	return &ListPoolsResult{
		Pools: pools,
	}, nil
}
