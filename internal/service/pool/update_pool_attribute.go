package pool

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type UpdatePoolAttributeInput struct {
	PoolID      string
	AttributeID string
	Required    *bool
	Mutable     *bool
}

type UpdatePoolAttributeResult struct {
	PoolAttribute *pool.PoolAttribute
}

func (s *service) UpdatePoolAttribute(ctx context.Context, input UpdatePoolAttributeInput) (*UpdatePoolAttributeResult, error) {
	if input.PoolID == "" {
		return nil, errors.New("pool ID is required")
	}

	if input.AttributeID == "" {
		return nil, errors.New("attribute ID is required")
	}

	poolAttr, err := s.poolAttrRepo.FindByPoolIDAndAttributeID(ctx, pool.NewPoolID(input.PoolID), attr.NewAttributeID(input.AttributeID))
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
		pool.NewPoolID(input.PoolID),
		attr.NewAttributeID(input.AttributeID),
		required,
		mutable,
	)

	if err := s.poolAttrRepo.Update(ctx, updatedPoolAttr); err != nil {
		return nil, err
	}

	return &UpdatePoolAttributeResult{
		PoolAttribute: updatedPoolAttr,
	}, nil
}
