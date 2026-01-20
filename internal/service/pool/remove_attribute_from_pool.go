package pool

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) RemoveAttributeFromPool(ctx context.Context, input service.RemoveAttributeFromPoolCmd) (*service.RemoveAttributeFromPoolResult, error) {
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

	return &service.RemoveAttributeFromPoolResult{
		Success: true,
	}, nil
}
