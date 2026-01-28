package tokenpolicy

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type ListTokenPoliciesCmd struct {
	PoolID    *pool.PoolID
	TokenType *tokenpolicy.TokenType
	Limit     int
	Offset    int
}

type ListTokenPoliciesResult struct {
	Policies []TokenPolicyView
}

type ListTokenPoliciesService interface {
	Execute(ctx context.Context, cmd ListTokenPoliciesCmd) (*ListTokenPoliciesResult, error)
}

type listTokenPoliciesService struct {
	tokenPolicyRepo repo.TokenPolicyRepository
	poolRepo        repo.PoolRepository
}

func NewListTokenPoliciesService(
	tokenPolicyRepo repo.TokenPolicyRepository,
	poolRepo repo.PoolRepository,
) ListTokenPoliciesService {
	return &listTokenPoliciesService{
		tokenPolicyRepo: tokenPolicyRepo,
		poolRepo:        poolRepo,
	}
}

func (s *listTokenPoliciesService) Execute(ctx context.Context, cmd ListTokenPoliciesCmd) (*ListTokenPoliciesResult, error) {
	policies, err := s.tokenPolicyRepo.FindByPoolID(ctx, pool.PoolID(""), repo.ListOptions{
		Limit:  cmd.Limit,
		Offset: cmd.Offset,
	}, &repo.TokenPolicyRepositoryListFilter{
		PoolID:    cmd.PoolID,
		TokenType: cmd.TokenType,
	})
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to list token policies", err)
	}

	// Create a map of internal pool IDs to public PoolIDs
	poolMap := make(map[pool.PoolInternalID]string)
	for _, p := range policies {
		if _, exists := poolMap[p.PoolID()]; !exists {
			poolEntity, err := s.poolRepo.FindByID(ctx, p.PoolID())
			if err != nil {
				return nil, merr.New(merr.ErrInternalServerError, "failed to find pool", err)
			}
			if poolEntity == nil {
				return nil, merr.New(merr.ErrNotFound, "pool not found", nil)
			}
			poolMap[p.PoolID()] = poolEntity.PoolID().String()
		}
	}

	views := make([]TokenPolicyView, len(policies))
	for i, p := range policies {
		views[i] = NewTokenPolicyFromDomain(p, poolMap[p.PoolID()])
	}

	return &ListTokenPoliciesResult{
		Policies: views,
	}, nil
}
