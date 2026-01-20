package pool

import (
	"context"
	"errors"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) CreatePool(ctx context.Context, input service.CreatePoolCmd) (*service.CreatePoolResult, error) {
	if input.Name == "" {
		return nil, errors.New("pool name is required")
	}

	// Check if pool name already exists
	existing, err := s.poolRepo.FindByName(ctx, pool.NewPoolName(input.Name))
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("pool name already exists")
	}

	now := time.Now()

	id, err := s.randGen.GenerateUUID()
	if err != nil {
		return nil, err
	}
	poolID := pool.NewPoolID(id)

	p := pool.NewPool(
		poolID,
		pool.NewPoolName(input.Name),
		pool.NewPoolDescription(input.Description),
		now,
		now,
	)

	if err := s.poolRepo.Create(ctx, p); err != nil {
		return nil, err
	}

	return &service.CreatePoolResult{
		PoolID: poolID.String(),
	}, nil
}
