package tokenpolicy

import (
	"context"
	"time"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-lab/mc-idp/internal/domain/signingkey"
	"github.com/mandacode-lab/mc-idp/internal/domain/tokenpolicy"
	"github.com/mandacode-lab/mc-idp/internal/port/jwk"
	"github.com/mandacode-lab/mc-idp/internal/port/repo"
)

type UpdateTokenPolicyCmd struct {
	PolicyID  tokenpolicy.TokenPolicyID
	Name      *tokenpolicy.TokenPolicyName
	Audiences *[]tokenpolicy.Audience
	Duration  *time.Duration
	KeyID     *signingkey.KeyID
}

type UpdateTokenPolicyService interface {
	Execute(ctx context.Context, cmd UpdateTokenPolicyCmd) error
}

type updateTokenPolicyService struct {
	tokenPolicyRepo repo.TokenPolicyRepository
	poolRepo        repo.PoolRepository
	signingKeyRepo  repo.SigningKeyRepository
	jwkCacheStore   jwk.JWKCacheStore
}

func NewUpdateTokenPolicyService(
	tokenPolicyRepo repo.TokenPolicyRepository,
	poolRepo repo.PoolRepository,
	signingKeyRepo repo.SigningKeyRepository,
	jwkCacheStore jwk.JWKCacheStore,
) UpdateTokenPolicyService {
	return &updateTokenPolicyService{
		tokenPolicyRepo: tokenPolicyRepo,
		poolRepo:        poolRepo,
		signingKeyRepo:  signingKeyRepo,
		jwkCacheStore:   jwkCacheStore,
	}
}

func (s *updateTokenPolicyService) Execute(ctx context.Context, cmd UpdateTokenPolicyCmd) error {
	policy, err := s.tokenPolicyRepo.FindByID(ctx, cmd.PolicyID)
	if err != nil {
		return merr.New(merr.ErrInternal, "failed to find token policy", err)
	}
	if policy == nil {
		return merr.New(merr.ErrNotFound, "token policy not found", nil)
	}

	if cmd.KeyID != nil {
		key, err := s.signingKeyRepo.FindByKeyID(ctx, *cmd.KeyID)
		if err != nil {
			return merr.New(merr.ErrInternal, "failed to find signing key", err)
		}
		if key == nil {
			return merr.New(merr.ErrNotFound, "signing key not found", nil)
		}
	}

	if cmd.Name != nil {
		policy.SetName(*cmd.Name)
	}
	if cmd.Audiences != nil {
		policy.SetAudiences(*cmd.Audiences)
	}
	if cmd.Duration != nil {
		policy.SetDuration(*cmd.Duration)
	}
	if cmd.KeyID != nil {
		policy.SetCurrentKeyID(*cmd.KeyID)
	}

	if err := s.tokenPolicyRepo.Update(ctx, policy); err != nil {
		return merr.New(merr.ErrInternal, "failed to update token policy", err)
	}

	if cmd.KeyID != nil {
		poolEntity, err := s.poolRepo.FindByID(ctx, policy.PoolID())
		if err != nil {
			return merr.New(merr.ErrInternal, "failed to find pool", err)
		}
		if poolEntity == nil {
			return merr.New(merr.ErrNotFound, "pool not found", nil)
		}

		_ = s.jwkCacheStore.DeleteByPoolID(ctx, poolEntity.PoolID())
	}

	return nil
}
