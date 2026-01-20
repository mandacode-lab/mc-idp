package pool

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) DeletePool(ctx context.Context, input service.DeletePoolCmd) (*service.DeletePoolResult, error) {
	p, err := s.poolRepo.FindByID(ctx, input.PoolID)
	if err != nil {
		return nil, err
	}

	if p == nil {
		return nil, errors.New("pool not found")
	}

	// Delete all pool attributes first
	if err := s.poolAttrRepo.DeleteByPoolID(ctx, input.PoolID); err != nil {
		return nil, err
	}

	if err := s.poolRepo.Delete(ctx, input.PoolID); err != nil {
		return nil, err
	}

	return &service.DeletePoolResult{
		Success: true,
	}, nil
}
