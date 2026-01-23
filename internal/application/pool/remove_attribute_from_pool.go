package pool

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type RemoveAttributeFromPoolCmd struct {
	PoolID      pool.PoolID
	AttributeID attr.AttributeID
}

type RemoveAttributeFromPoolService interface {
	Execute(ctx context.Context, cmd RemoveAttributeFromPoolCmd) error
}

type removeAttributeFromPoolService struct {
	poolRepo repo.PoolRepository
}

func NewRemoveAttributeFromPoolService(poolRepo repo.PoolRepository) RemoveAttributeFromPoolService {
	return &removeAttributeFromPoolService{
		poolRepo: poolRepo,
	}
}

var _ RemoveAttributeFromPoolService = (*removeAttributeFromPoolService)(nil)

func (s *removeAttributeFromPoolService) Execute(ctx context.Context, cmd RemoveAttributeFromPoolCmd) error {
	p, err := s.poolRepo.FindByPoolID(ctx, cmd.PoolID)
	if err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to find pool", err)
	}

	if p == nil {
		return merr.New(merr.ErrNotFound, "pool not found", nil)
	}

	p.RemoveAttribute(cmd.AttributeID)

	if err := s.poolRepo.Update(ctx, p); err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to update pool", err)
	}

	return nil
}
