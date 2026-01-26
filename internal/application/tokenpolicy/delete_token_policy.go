package tokenpolicy

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/port/jwk"
	"github.com/mandacode-com/mandacode-idp/internal/port/logger"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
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

var _ DeleteTokenPolicyService = (*deleteTokenPolicyService)(nil)

func (s *deleteTokenPolicyService) Execute(ctx context.Context, cmd DeleteTokenPolicyCmd) error {
	log := s.logger.WithContext(ctx)
	log.Info("deleting token policy",
		logger.String("policy_id", cmd.PolicyID.String()),
	)

	// Get the policy first to find pool ID
	policy, err := s.tokenPolicyRepo.FindByID(ctx, cmd.PolicyID)
	if err != nil {
		log.Error("failed to find token policy", logger.String("policy_id", cmd.PolicyID.String()), logger.Err(err))
		return merr.New(merr.ErrInternalServerError, "failed to find token policy", err)
	}
	if policy == nil {
		log.Warn("token policy not found", logger.String("policy_id", cmd.PolicyID.String()))
		return merr.New(merr.ErrNotFound, "token policy not found", nil)
	}

	// Get pool to get PoolID
	poolEntity, err := s.poolRepo.FindByID(ctx, policy.PoolID())
	if err != nil {
		log.Error("failed to find pool", logger.String("pool_internal_id", policy.PoolID().String()), logger.Err(err))
		return merr.New(merr.ErrInternalServerError, "failed to find pool", err)
	}
	if poolEntity == nil {
		log.Warn("pool not found", logger.String("pool_internal_id", policy.PoolID().String()))
		return merr.New(merr.ErrNotFound, "pool not found", nil)
	}

	// Delete the policy
	if err := s.tokenPolicyRepo.Delete(ctx, cmd.PolicyID); err != nil {
		log.Error("failed to delete token policy", logger.String("policy_id", cmd.PolicyID.String()), logger.Err(err))
		return merr.New(merr.ErrInternalServerError, "failed to delete token policy", err)
	}

	// Clear JWK Set store
	if err := s.jwkSetStore.DeleteByPoolID(ctx, poolEntity.PoolID()); err != nil {
		log.Warn("failed to delete JWK set", logger.String("pool_id", poolEntity.PoolID().String()), logger.Err(err))
	}

	log.Info("token policy deleted",
		logger.String("policy_id", cmd.PolicyID.String()),
		logger.String("pool_id", poolEntity.PoolID().String()),
	)

	return nil
}
