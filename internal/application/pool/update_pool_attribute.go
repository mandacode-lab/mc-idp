package pool

import (
	"context"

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
	p, err := s.poolRepo.FindByID(ctx, cmd.PoolID)
	if err != nil {
		return err
	}

	if p == nil {
		return err
	}

	p.UpdateAttribute(cmd.AttributeID, cmd.Required, cmd.Mutable)

	if err := s.poolRepo.Update(ctx, p); err != nil {
		return err
	}

	return nil
}
