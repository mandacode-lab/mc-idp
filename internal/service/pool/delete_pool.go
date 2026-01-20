package pool

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// DeletePool implements [service.PoolService].
func (s *Service) DeletePool(ctx context.Context, input service.DeletePoolCmd) (*service.DeletePoolResult, error) {
	if err := s.poolRepo.Delete(ctx, input.PoolID); err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to delete pool", err)
	}

	return &service.DeletePoolResult{
		Success: true,
	}, nil
}
