package pool

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type UpdatePoolCmd struct {
	PoolID      pool.PoolID
	Name        *pool.PoolName
	Description *pool.PoolDescription
	Audiences   *[]domain.Audience
	Issuer      *pool.Issuer
}

type UpdatePoolResult struct {
	Pool *pool.Pool
}

type UpdatePoolService interface {
	Execute(ctx context.Context, cmd UpdatePoolCmd) (*UpdatePoolResult, error)
}

type updatePoolService struct {
	poolRepo repo.PoolRepository
}

func NewUpdatePoolService(poolRepo repo.PoolRepository) UpdatePoolService {
	return &updatePoolService{
		poolRepo: poolRepo,
	}
}

var _ UpdatePoolService = (*updatePoolService)(nil)

func (s *updatePoolService) Execute(ctx context.Context, cmd UpdatePoolCmd) (*UpdatePoolResult, error) {
	p, err := s.poolRepo.FindByID(ctx, cmd.PoolID)
	if err != nil {
		return nil, err
	}

	if p == nil {
		return nil, err
	}

	if cmd.Name != nil {
		p.UpdateName(*cmd.Name)
	}

	if cmd.Description != nil {
		p.UpdateDescription(*cmd.Description)
	}

	if cmd.Audiences != nil {
		p.UpdateAudiences(*cmd.Audiences)
	}

	if cmd.Issuer != nil {
		p.UpdateIssuer(*cmd.Issuer)
	}

	if err := s.poolRepo.Update(ctx, p); err != nil {
		return nil, err
	}

	return &UpdatePoolResult{
		Pool: p,
	}, nil
}
