package pool

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// GetPoolAttributes implements [service.PoolService].
func (s *Service) GetPoolAttributes(ctx context.Context, input service.GetPoolAttributesCmd) (*service.GetPoolAttributesResult, error) {
	p, err := s.poolRepo.FindByID(ctx, input.PoolID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find pool", err)
	}

	if p == nil {
		return nil, merr.New(merr.ErrNotFound, "pool not found", nil)
	}

	attributes := p.Attributes()

	// Convert map to slice of pointers
	poolAttributes := make([]*pool.PoolAttribute, 0, len(attributes))
	for _, attr := range attributes {
		attrCopy := attr
		poolAttributes = append(poolAttributes, &attrCopy)
	}

	return &service.GetPoolAttributesResult{
		PoolAttributes: poolAttributes,
	}, nil
}
