package tokenpolicy

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-lab/mc-idp/internal/domain/tokenpolicy"
	"github.com/mandacode-lab/mc-idp/internal/port/jwk"
	"github.com/mandacode-lab/mc-idp/internal/port/repo"
)

type DeleteTokenPolicyCmd struct {
	PolicyID tokenpolicy.TokenPolicyID
}

type DeleteTokenPolicyService interface {
	Execute(ctx context.Context, cmd DeleteTokenPolicyCmd) error
}

type deleteTokenPolicyService struct {
	tokenPolicyRepo repo.TokenPolicyRepository
	poolRepo        repo.PoolRepository
	jwkCacheStore   jwk.JWKCacheStore
}

func NewDeleteTokenPolicyService(
	tokenPolicyRepo repo.TokenPolicyRepository,
	poolRepo repo.PoolRepository,
	jwkCacheStore jwk.JWKCacheStore,
) DeleteTokenPolicyService {
	return &deleteTokenPolicyService{
		tokenPolicyRepo: tokenPolicyRepo,
		poolRepo:        poolRepo,
		jwkCacheStore:   jwkCacheStore,
	}
}

func (s *deleteTokenPolicyService) Execute(ctx context.Context, cmd DeleteTokenPolicyCmd) error {
	policy, err := s.tokenPolicyRepo.FindByID(ctx, cmd.PolicyID)
	if err != nil {
		return merr.New(merr.ErrInternal, "failed to find token policy", err)
	}
	if policy == nil {
		return merr.New(merr.ErrNotFound, "token policy not found", nil)
	}

	poolEntity, err := s.poolRepo.FindByID(ctx, policy.PoolID())
	if err != nil {
		return merr.New(merr.ErrInternal, "failed to find pool", err)
	}
	if poolEntity == nil {
		return merr.New(merr.ErrNotFound, "pool not found", nil)
	}

	if err := s.tokenPolicyRepo.Delete(ctx, cmd.PolicyID); err != nil {
		return merr.New(merr.ErrInternal, "failed to delete token policy", err)
	}

	_ = s.jwkCacheStore.DeleteByPoolID(ctx, poolEntity.PoolID())

	return nil
}
