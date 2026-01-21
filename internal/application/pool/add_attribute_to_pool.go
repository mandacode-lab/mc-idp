package pool

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type AddAttributeToPoolCmd struct {
	PoolID      pool.PoolID
	AttributeID attr.AttributeID
	Required    bool
	Mutable     bool
}

type AddAttributeToPoolService interface {
	Execute(ctx context.Context, cmd AddAttributeToPoolCmd) error
}

type addAttributeToPoolService struct {
	poolRepo repo.PoolRepository
}

func NewAddAttributeToPoolService(poolRepo repo.PoolRepository) AddAttributeToPoolService {
	return &addAttributeToPoolService{
		poolRepo: poolRepo,
	}
}

var _ AddAttributeToPoolService = (*addAttributeToPoolService)(nil)

func (s *addAttributeToPoolService) Execute(ctx context.Context, cmd AddAttributeToPoolCmd) error {
	p, err := s.poolRepo.FindByID(ctx, cmd.PoolID)
	if err != nil {
		return err
	}

	if p == nil {
		return err
	}

	p.AddAttribute(cmd.AttributeID, cmd.Required, cmd.Mutable)

	if err := s.poolRepo.Update(ctx, p); err != nil {
		return err
	}

	return nil
}
