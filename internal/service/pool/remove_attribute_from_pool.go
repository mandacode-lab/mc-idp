package pool

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// RemoveAttributeFromPool implements [service.PoolService].
func (s *Service) RemoveAttributeFromPool(ctx context.Context, input service.RemoveAttributeFromPoolCmd) error {
	p, err := s.poolRepo.FindByID(ctx, input.PoolID)
	if err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to find pool", err)
	}

	if p == nil {
		return merr.New(merr.ErrNotFound, "pool not found", nil)
	}

	p.RemoveAttribute(input.AttributeID)

	if err := s.poolRepo.Update(ctx, p); err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to remove attribute from pool", err)
	}

	return nil
}
