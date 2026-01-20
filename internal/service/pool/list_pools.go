package pool

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// ListPools implements [service.PoolService].
func (s *Service) ListPools(ctx context.Context, input service.ListPoolsCmd) (*service.ListPoolsResult, error) {
	pools, err := s.poolRepo.List(ctx, repo.ListOptions{
		Limit:  input.Limit,
		Offset: input.Offset,
	}, &repo.PoolRepositoryListFilter{
		NameContains: input.NameContains,
	})
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to list pools", err)
	}

	return &service.ListPoolsResult{
		Pools: pools,
	}, nil
}
