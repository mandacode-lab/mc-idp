package pool

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type AddAttributeToPoolInput struct {
	PoolID      string
	AttributeID string
	Required    bool
	Mutable     bool
}

type AddAttributeToPoolResult struct {
	Success bool
}

func (s *service) AddAttributeToPool(ctx context.Context, input AddAttributeToPoolInput) (*AddAttributeToPoolResult, error) {
	if input.PoolID == "" {
		return nil, errors.New("pool ID is required")
	}

	if input.AttributeID == "" {
		return nil, errors.New("attribute ID is required")
	}

	// Verify pool exists
	p, err := s.poolRepo.FindByID(ctx, pool.NewPoolID(input.PoolID))
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, errors.New("pool not found")
	}

	// Verify attribute exists
	attribute, err := s.attrRepo.FindByID(ctx, attr.NewAttributeID(input.AttributeID))
	if err != nil {
		return nil, err
	}
	if attribute == nil {
		return nil, errors.New("attribute not found")
	}

	// Check if attribute is already added to pool
	existing, err := s.poolAttrRepo.FindByPoolIDAndAttributeID(ctx, pool.NewPoolID(input.PoolID), attr.NewAttributeID(input.AttributeID))
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("attribute already exists in pool")
	}

	poolAttr := pool.NewPoolAttribute(
		pool.NewPoolID(input.PoolID),
		attr.NewAttributeID(input.AttributeID),
		input.Required,
		input.Mutable,
	)

	if err := s.poolAttrRepo.Create(ctx, poolAttr); err != nil {
		return nil, err
	}

	return &AddAttributeToPoolResult{
		Success: true,
	}, nil
}
