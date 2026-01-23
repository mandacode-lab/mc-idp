package pool

import (
	"context"

	"github.com/go-mandacode/merr"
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
	p, err := s.poolRepo.FindByPoolID(ctx, cmd.PoolID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find pool", err)
	}

	if p == nil {
		return nil, merr.New(merr.ErrNotFound, "pool not found", nil)
	}

	attributes := p.Attributes()

	attrsSlice := make([]*pool.PoolAttribute, 0, len(attributes))
	for _, attr := range attributes {
		attrCopy := attr
		attrsSlice = append(attrsSlice, &attrCopy)
	}

	return &GetPoolAttributesResult{
		PoolAttributes: NewPoolAttributeSliceFromDomain(attrsSlice),
	}, nil
}
