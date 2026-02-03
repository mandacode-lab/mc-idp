package tokenpolicy

import (
	"context"
	"time"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-lab/mc-idp/internal/domain/signingkey"
	"github.com/mandacode-lab/mc-idp/internal/domain/tokenpolicy"
	"github.com/mandacode-lab/mc-idp/internal/port/jwk"
	"github.com/mandacode-lab/mc-idp/internal/port/logger"
	"github.com/mandacode-lab/mc-idp/internal/port/repo"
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

func (s *updateTokenPolicyService) Execute(ctx context.Context, cmd UpdateTokenPolicyCmd) error {
	log := s.logger.WithContext(ctx)
	log.Info().
		Str("policy_id", cmd.PolicyID.String()).
		Msg("updating token policy")

	policy, err := s.tokenPolicyRepo.FindByID(ctx, cmd.PolicyID)
	if err != nil {
		log.Error().
			Str("policy_id", cmd.PolicyID.String()).
			Err(err).
			Msg("failed to find token policy")
		return merr.New(merr.ErrInternal, "failed to find token policy", err)
	}
	if policy == nil {
		log.Warn().
			Str("policy_id", cmd.PolicyID.String()).
			Msg("token policy not found")
		return merr.New(merr.ErrNotFound, "token policy not found", nil)
	}

	// Verify signing key exists if provided
	if cmd.KeyID != nil {
		key, err := s.signingKeyRepo.FindByKeyID(ctx, *cmd.KeyID)
		if err != nil {
			log.Error().
				Str("key_id", cmd.KeyID.String()).
				Err(err).
				Msg("failed to find signing key")
			return merr.New(merr.ErrInternal, "failed to find signing key", err)
		}
		if key == nil {
			log.Warn().
				Str("key_id", cmd.KeyID.String()).
				Msg("signing key not found")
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
		log.Error().
			Str("policy_id", cmd.PolicyID.String()).
			Err(err).
			Msg("failed to update token policy")
		return merr.New(merr.ErrInternal, "failed to update token policy", err)
	}

	// Rebuild JWK Set if signing key was changed
	if cmd.KeyID != nil {
		poolEntity, err := s.poolRepo.FindByID(ctx, policy.PoolID())
		if err != nil {
			log.Error().
				Err(err).
				Msg("failed to find pool")
			return merr.New(merr.ErrInternal, "failed to find pool", err)
		}
		if poolEntity == nil {
			log.Warn().Msg("pool not found")
			return merr.New(merr.ErrNotFound, "pool not found", nil)
		}

		// Delete existing JWK Set to force rebuild
		if err := s.jwkSetStore.DeleteByPoolID(ctx, poolEntity.PoolID()); err != nil {
			log.Warn().
				Str("pool_id", poolEntity.PoolID().String()).
				Err(err).
				Msg("failed to delete existing JWK set")
		}
	}

	log.Info().
		Str("policy_id", cmd.PolicyID.String()).
		Msg("token policy updated")

	return nil
}
