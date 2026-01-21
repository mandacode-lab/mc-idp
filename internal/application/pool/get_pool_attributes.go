package pool

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type GetPoolAttributesCmd struct {
	PoolID pool.PoolID
}

type GetPoolAttributesResult struct {
	PoolAttributes []PoolAttributeView
}

type GetPoolAttributesService interface {
	Execute(ctx context.Context, cmd GetPoolAttributesCmd) (*GetPoolAttributesResult, error)
}

type getPoolAttributesService struct {
	poolRepo repo.PoolRepository
}

func NewGetPoolAttributesService(poolRepo repo.PoolRepository) GetPoolAttributesService {
	return &getPoolAttributesService{
		poolRepo: poolRepo,
	}
}

var _ GetPoolAttributesService = (*getPoolAttributesService)(nil)

func (s *getPoolAttributesService) Execute(ctx context.Context, cmd GetPoolAttributesCmd) (*GetPoolAttributesResult, error) {
	p, err := s.poolRepo.FindByID(ctx, cmd.PoolID)
	if err != nil {
		return nil, err
	}

	if p == nil {
		return nil, err
	}

	attributes := p.Attributes()

	// Convert map to slice of views
	poolAttributes := make([]PoolAttributeView, 0, len(attributes))
	for _, attr := range attributes {
		poolAttributes = append(poolAttributes, PoolAttributeView{
			AttributeID: string(attr.AttributeID()),
			Required:    attr.Required(),
			Mutable:     attr.Mutable(),
		})
	}

	return &GetPoolAttributesResult{
		PoolAttributes: poolAttributes,
	}, nil
}
