package pool

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) GetPool(ctx context.Context, input service.GetPoolCmd) (*service.GetPoolResult, error) {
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

	return &service.GetPoolResult{
		Pool: p,
	}, nil
}
