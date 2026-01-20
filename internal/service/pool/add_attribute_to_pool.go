package pool

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// AddAttributeToPool implements [service.PoolService].
func (s *Service) AddAttributeToPool(ctx context.Context, input service.AddAttributeToPoolCmd) error {
	p, err := s.poolRepo.FindByID(ctx, input.PoolID)
	if err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to find pool", err)
	}

	if p == nil {
		return merr.New(merr.ErrNotFound, "pool not found", nil)
	}

	p.AddAttribute(input.AttributeID, input.Required, input.Mutable)

	if err := s.poolRepo.Update(ctx, p); err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to add attribute to pool", err)
	}

	return nil
}
