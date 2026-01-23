package pool

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type UpdatePoolAttributeCmd struct {
	PoolID      pool.PoolID
	AttributeID attr.AttributeID
	Required    *bool
	Mutable     *bool
}

type UpdatePoolAttributeService interface {
	Execute(ctx context.Context, cmd UpdatePoolAttributeCmd) error
}

type updatePoolAttributeService struct {
	poolRepo repo.PoolRepository
}

func NewUpdatePoolAttributeService(poolRepo repo.PoolRepository) UpdatePoolAttributeService {
	return &updatePoolAttributeService{
		poolRepo: poolRepo,
	}
}

var _ UpdatePoolAttributeService = (*updatePoolAttributeService)(nil)

func (s *updatePoolAttributeService) Execute(ctx context.Context, cmd UpdatePoolAttributeCmd) error {
	p, err := s.poolRepo.FindByPoolID(ctx, cmd.PoolID)
	if err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to find pool", err)
	}

	if p == nil {
		return merr.New(merr.ErrNotFound, "pool not found", nil)
	}

	p.UpdateAttribute(cmd.AttributeID, cmd.Required, cmd.Mutable)

	if err := s.poolRepo.Update(ctx, p); err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to update pool", err)
	}

	return nil
}
