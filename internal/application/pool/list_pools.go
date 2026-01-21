package pool

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type ListPoolsCmd struct {
	NameContains *string
	Limit        int
	Offset       int
}

type ListPoolsResult struct {
	Pools []*pool.Pool
}

type ListPoolsService interface {
	Execute(ctx context.Context, cmd ListPoolsCmd) (*ListPoolsResult, error)
}

type listPoolsService struct {
	poolRepo repo.PoolRepository
}

func NewListPoolsService(poolRepo repo.PoolRepository) ListPoolsService {
	return &listPoolsService{
		poolRepo: poolRepo,
	}
}

var _ ListPoolsService = (*listPoolsService)(nil)

func (s *listPoolsService) Execute(ctx context.Context, cmd ListPoolsCmd) (*ListPoolsResult, error) {
	pools, err := s.poolRepo.List(ctx, repo.ListOptions{
		Limit:  cmd.Limit,
		Offset: cmd.Offset,
	}, &repo.PoolRepositoryListFilter{
		NameContains: cmd.NameContains,
	})
	if err != nil {
		return nil, err
	}

	return &ListPoolsResult{
		Pools: pools,
	}, nil
}
