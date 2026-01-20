package pool

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) ListPools(ctx context.Context, input service.ListPoolsCmd) (*service.ListPoolsResult, error) {
	pools, err := s.poolRepo.List(ctx)
	if err != nil {
		return nil, err
	}

	return &service.ListPoolsResult{
		Pools: pools,
	}, nil
}
