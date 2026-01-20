package pool

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) UpdatePoolAttribute(ctx context.Context, input service.UpdatePoolAttributeCmd) (*service.UpdatePoolAttributeResult, error) {
	poolAttr, err := s.poolAttrRepo.FindByPoolIDAndAttributeID(ctx, input.PoolID, input.AttributeID)
	if err != nil {
		return nil, err
	}
	if poolAttr == nil {
		return nil, errors.New("pool attribute not found")
	}

	// Pool attribute doesn't have update methods in domain, so we need to recreate it
	required := poolAttr.Required()
	mutable := poolAttr.Mutable()

	if input.Required != nil {
		required = *input.Required
	}

	if input.Mutable != nil {
		mutable = *input.Mutable
	}

	updatedPoolAttr := pool.NewPoolAttribute(
		input.PoolID,
		input.AttributeID,
		required,
		mutable,
	)

	if err := s.poolAttrRepo.Update(ctx, updatedPoolAttr); err != nil {
		return nil, err
	}

	return &service.UpdatePoolAttributeResult{
		PoolAttribute: updatedPoolAttr,
	}, nil
}
