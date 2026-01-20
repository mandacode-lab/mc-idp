package pool

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) UpdatePool(ctx context.Context, input service.UpdatePoolCmd) (*service.UpdatePoolResult, error) {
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

	if input.Name != nil {
		if *input.Name == "" {
			return nil, errors.New("pool name cannot be empty")
		}

		// Check if new name already exists
		existing, err := s.poolRepo.FindByName(ctx, pool.NewPoolName(*input.Name))
		if err != nil {
			return nil, err
		}
		if existing != nil {
			return nil, errors.New("pool name already exists")
		}

		p.UpdateName(pool.NewPoolName(*input.Name))
	}

	if input.Description != nil {
		p.UpdateDescription(pool.NewPoolDescription(*input.Description))
	}

	if err := s.poolRepo.Update(ctx, p); err != nil {
		return nil, err
	}

	return &service.UpdatePoolResult{
		Pool: p,
	}, nil
}
