package pool

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) GetPool(ctx context.Context, input service.GetPoolCmd) (*service.GetPoolResult, error) {
	p, err := s.poolRepo.FindByID(ctx, input.PoolID)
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
