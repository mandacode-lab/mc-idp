package pool

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) AddAttributeToPool(ctx context.Context, input service.AddAttributeToPoolCmd) (*service.AddAttributeToPoolResult, error) {
	// Verify pool exists
	p, err := s.poolRepo.FindByID(ctx, input.PoolID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errors.New("pool not found")
	}

	// Verify attribute exists
	attribute, err := s.attrRepo.FindByID(ctx, input.AttributeID)
	if err != nil {
		return nil, err
	}
	if attribute == nil {
		return nil, errors.New("attribute not found")
	}

	// Check if attribute is already added to pool
	existing, err := s.poolAttrRepo.FindByPoolIDAndAttributeID(ctx, input.PoolID, input.AttributeID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("attribute already exists in pool")
	}

	poolAttr := pool.NewPoolAttribute(
		input.PoolID,
		input.AttributeID,
		input.Required,
		input.Mutable,
	)

	if err := s.poolAttrRepo.Create(ctx, poolAttr); err != nil {
		return nil, err
	}

	return &service.AddAttributeToPoolResult{
		Success: true,
	}, nil
}
