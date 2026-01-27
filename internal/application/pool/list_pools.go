package pool

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type ListPoolsCmd struct {
	NameContains *string
	Limit        int
	Offset       int
}

type ListPoolsResult struct {
	Pools []PoolView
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
		return nil, merr.New(merr.ErrInternalServerError, "failed to list pools", err)
	}

	return &ListPoolsResult{
		Pools: NewPoolSliceFromDomain(pools),
	}, nil
}
