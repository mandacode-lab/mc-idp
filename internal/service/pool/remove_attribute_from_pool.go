package pool

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type RemoveAttributeFromPoolInput struct {
	PoolID      string
	AttributeID string
}

type RemoveAttributeFromPoolResult struct {
	Success bool
}

func (s *service) RemoveAttributeFromPool(ctx context.Context, input RemoveAttributeFromPoolInput) (*RemoveAttributeFromPoolResult, error) {
	if input.PoolID == "" {
		return nil, errors.New("pool ID is required")
	}

	if input.AttributeID == "" {
		return nil, errors.New("attribute ID is required")
	}

	// Verify pool attribute exists
	poolAttr, err := s.poolAttrRepo.FindByPoolIDAndAttributeID(ctx, pool.NewPoolID(input.PoolID), attr.NewAttributeID(input.AttributeID))
	if err != nil {
		return nil, err
	}
	if poolAttr == nil {
		return nil, errors.New("pool attribute not found")
	}

	if err := s.poolAttrRepo.Delete(ctx, pool.NewPoolID(input.PoolID), attr.NewAttributeID(input.AttributeID)); err != nil {
		return nil, err
	}

	return &RemoveAttributeFromPoolResult{
		Success: true,
	}, nil
}
