package pool

import (
	"context"
	"errors"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type CreatePoolInput struct {
	Name        string
	Description string
}

type CreatePoolResult struct {
	PoolID string
}

func (s *service) CreatePool(ctx context.Context, input CreatePoolInput) (*CreatePoolResult, error) {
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

	return &CreatePoolResult{
		PoolID: poolID.String(),
	}, nil
}
