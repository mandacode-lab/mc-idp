package pool

import (
	"context"
	"time"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// CreatePool implements [service.PoolService].
func (s *Service) CreatePool(ctx context.Context, input service.CreatePoolCmd) (*service.CreatePoolResult, error) {
	poolIDStr, err := s.randGen.GenerateUUID()
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to generate pool ID", err)
	}

	now := time.Now()
	poolID := pool.PoolID(poolIDStr)

	newPool := pool.NewPool(
		poolID,
		input.Name,
		input.Description,
		[]domain.Audience{},    // audiences
		[]pool.PoolAttribute{}, // attributes
		pool.Issuer(""),        // issuer
		now,
		now,
	)

	if err := s.poolRepo.Create(ctx, newPool); err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to create pool", err)
	}

	return &service.CreatePoolResult{
		PoolID: poolID,
	}, nil
}
