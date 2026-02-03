package tokenpolicy

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-lab/mc-idp/internal/domain/tokenpolicy"
	"github.com/mandacode-lab/mc-idp/internal/port/jwk"
	"github.com/mandacode-lab/mc-idp/internal/port/logger"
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
	jwkSetStore     jwk.JWKSetStore
	logger          logger.Logger
}

func NewDeleteTokenPolicyService(
	tokenPolicyRepo repo.TokenPolicyRepository,
	poolRepo repo.PoolRepository,
	jwkSetStore jwk.JWKSetStore,
	logger logger.Logger,
) DeleteTokenPolicyService {
	return &deleteTokenPolicyService{
		tokenPolicyRepo: tokenPolicyRepo,
		poolRepo:        poolRepo,
		jwkSetStore:     jwkSetStore,
		logger:          logger,
	}
}

func (s *deleteTokenPolicyService) Execute(ctx context.Context, cmd DeleteTokenPolicyCmd) error {
	log := s.logger.WithContext(ctx)
	log.Info().
		Str("policy_id", cmd.PolicyID.String()).
		Msg("deleting token policy")

	// Get the policy first to find pool ID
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

	// Get pool to get PoolID
	poolEntity, err := s.poolRepo.FindByID(ctx, policy.PoolID())
	if err != nil {
		return merr.New(merr.ErrInternal, "failed to find pool", err)
	}
	if poolEntity == nil {
		return merr.New(merr.ErrNotFound, "pool not found", nil)
	}

	// Delete the policy
	if err := s.tokenPolicyRepo.Delete(ctx, cmd.PolicyID); err != nil {
		log.Error().
			Str("policy_id", cmd.PolicyID.String()).
			Err(err).
			Msg("failed to delete token policy")
		return merr.New(merr.ErrInternal, "failed to delete token policy", err)
	}

	// Clear JWK Set store
	if err := s.jwkSetStore.DeleteByPoolID(ctx, poolEntity.PoolID()); err != nil {
		log.Warn().
			Str("pool_id", poolEntity.PoolID().String()).
			Err(err).
			Msg("failed to delete JWK set")
	}

	log.Info().
		Str("policy_id", cmd.PolicyID.String()).
		Str("pool_id", poolEntity.PoolID().String()).
		Msg("token policy deleted")

	return nil
}
