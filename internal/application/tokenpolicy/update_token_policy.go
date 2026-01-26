package tokenpolicy

import (
	"context"
	"time"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/port/jwk"
	"github.com/mandacode-com/mandacode-idp/internal/port/logger"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type UpdateTokenPolicyCmd struct {
	PolicyID  tokenpolicy.TokenPolicyID
	Name      *tokenpolicy.TokenPolicyName
	Audiences *[]tokenpolicy.Audience
	Duration  *time.Duration
	KeyID     *signingkey.KeyID // optional: assign new signing key
}

type UpdateTokenPolicyService interface {
	Execute(ctx context.Context, cmd UpdateTokenPolicyCmd) error
}

type updateTokenPolicyService struct {
	tokenPolicyRepo repo.TokenPolicyRepository
	poolRepo        repo.PoolRepository
	signingKeyRepo  repo.SigningKeyRepository
	jwkSetStore     jwk.JWKSetStore
	logger          logger.Logger
}

func NewUpdateTokenPolicyService(
	tokenPolicyRepo repo.TokenPolicyRepository,
	poolRepo repo.PoolRepository,
	signingKeyRepo repo.SigningKeyRepository,
	jwkSetStore jwk.JWKSetStore,
	logger logger.Logger,
) UpdateTokenPolicyService {
	return &updateTokenPolicyService{
		tokenPolicyRepo: tokenPolicyRepo,
		poolRepo:        poolRepo,
		signingKeyRepo:  signingKeyRepo,
		jwkSetStore:     jwkSetStore,
		logger:          logger,
	}
}

var _ UpdateTokenPolicyService = (*updateTokenPolicyService)(nil)

func (s *updateTokenPolicyService) Execute(ctx context.Context, cmd UpdateTokenPolicyCmd) error {
	log := s.logger.WithContext(ctx)
	log.Info("updating token policy",
		logger.String("policy_id", cmd.PolicyID.String()),
	)

	policy, err := s.tokenPolicyRepo.FindByID(ctx, cmd.PolicyID)
	if err != nil {
		log.Error("failed to find token policy", logger.String("policy_id", cmd.PolicyID.String()), logger.Err(err))
		return merr.New(merr.ErrInternalServerError, "failed to find token policy", err)
	}
	if policy == nil {
		log.Warn("token policy not found", logger.String("policy_id", cmd.PolicyID.String()))
		return merr.New(merr.ErrNotFound, "token policy not found", nil)
	}

	// Verify signing key exists if provided
	if cmd.KeyID != nil {
		key, err := s.signingKeyRepo.Find(ctx, *cmd.KeyID)
		if err != nil {
			log.Error("failed to find signing key", logger.String("key_id", cmd.KeyID.String()), logger.Err(err))
			return merr.New(merr.ErrInternalServerError, "failed to find signing key", err)
		}
		if key == nil {
			log.Warn("signing key not found", logger.String("key_id", cmd.KeyID.String()))
			return merr.New(merr.ErrNotFound, "signing key not found", nil)
		}
	}

	// Update fields if provided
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
		log.Error("failed to update token policy", logger.String("policy_id", cmd.PolicyID.String()), logger.Err(err))
		return merr.New(merr.ErrInternalServerError, "failed to update token policy", err)
	}

	// Rebuild JWK Set if signing key was changed
	if cmd.KeyID != nil {
		poolEntity, err := s.poolRepo.FindByID(ctx, policy.PoolID())
		if err != nil {
			log.Error("failed to find pool", logger.String("pool_internal_id", policy.PoolID().String()), logger.Err(err))
			return merr.New(merr.ErrInternalServerError, "failed to find pool", err)
		}
		if poolEntity == nil {
			log.Warn("pool not found", logger.String("pool_internal_id", policy.PoolID().String()))
			return merr.New(merr.ErrNotFound, "pool not found", nil)
		}

		// Delete existing JWK Set to force rebuild
		if err := s.jwkSetStore.DeleteByPoolID(ctx, poolEntity.PoolID()); err != nil {
			log.Warn("failed to delete existing JWK set", logger.String("pool_id", poolEntity.PoolID().String()), logger.Err(err))
		}
	}

	log.Info("token policy updated",
		logger.String("policy_id", cmd.PolicyID.String()),
	)

	return nil
}
