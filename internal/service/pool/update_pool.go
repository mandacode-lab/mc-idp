package pool

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) UpdatePool(ctx context.Context, input service.UpdatePoolCmd) (*service.UpdatePoolResult, error) {
	p, err := s.poolRepo.FindByID(ctx, input.PoolID)
	if err != nil {
		return nil, err
	}

	if p == nil {
		return nil, errors.New("pool not found")
	}

	if input.Name != nil {
		// Check if new name already exists
		existing, err := s.poolRepo.FindByName(ctx, *input.Name)
		if err != nil {
			return nil, err
		}
		if existing != nil {
			return nil, errors.New("pool name already exists")
		}

		p.UpdateName(*input.Name)
	}

	if input.Description != nil {
		p.UpdateDescription(*input.Description)
	}

	if err := s.poolRepo.Update(ctx, p); err != nil {
		return nil, err
	}

	return &service.UpdatePoolResult{
		Pool: p,
	}, nil
}
