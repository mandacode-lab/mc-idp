package pool

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// UpdatePool implements [service.PoolService].
func (s *Service) UpdatePool(ctx context.Context, input service.UpdatePoolCmd) (*service.UpdatePoolResult, error) {
	p, err := s.poolRepo.FindByID(ctx, input.PoolID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find pool", err)
	}

	if p == nil {
		return nil, merr.New(merr.ErrNotFound, "pool not found", nil)
	}

	if input.Name != nil {
		p.UpdateName(*input.Name)
	}

	if input.Description != nil {
		p.UpdateDescription(*input.Description)
	}

	if input.Audiences != nil {
		p.UpdateAudiences(*input.Audiences)
	}

	if input.Issuer != nil {
		p.UpdateIssuer(*input.Issuer)
	}

	if err := s.poolRepo.Update(ctx, p); err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to update pool", err)
	}

	return &service.UpdatePoolResult{
		Pool: p,
	}, nil
}
