package pool

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) RemoveAttributeFromPool(ctx context.Context, input service.RemoveAttributeFromPoolCmd) (*service.RemoveAttributeFromPoolResult, error) {
	// Verify pool attribute exists
	poolAttr, err := s.poolAttrRepo.FindByPoolIDAndAttributeID(ctx, input.PoolID, input.AttributeID)
	if err != nil {
		return nil, err
	}
	if poolAttr == nil {
		return nil, errors.New("pool attribute not found")
	}

	if err := s.poolAttrRepo.Delete(ctx, input.PoolID, input.AttributeID); err != nil {
		return nil, err
	}

	return &service.RemoveAttributeFromPoolResult{
		Success: true,
	}, nil
}
