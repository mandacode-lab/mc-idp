package tokenpolicy

import (
	"context"
	"time"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-lab/mc-idp/internal/domain/pool"
	"github.com/mandacode-lab/mc-idp/internal/domain/signingkey"
	"github.com/mandacode-lab/mc-idp/internal/domain/tokenpolicy"
	"github.com/mandacode-lab/mc-idp/internal/port/jwk"
	"github.com/mandacode-lab/mc-idp/internal/port/logger"
	"github.com/mandacode-lab/mc-idp/internal/port/repo"
	"github.com/oklog/ulid/v2"
)

type CreateTokenPolicyCmd struct {
	PoolID    pool.PoolID
	Name      tokenpolicy.TokenPolicyName
	TokenType tokenpolicy.TokenType
	Audiences []tokenpolicy.Audience
	Duration  time.Duration
	KeyID     signingkey.KeyID
}

type CreateTokenPolicyResult struct {
	PolicyID tokenpolicy.TokenPolicyID
}

type CreateTokenPolicyService interface {
	Execute(ctx context.Context, cmd CreateTokenPolicyCmd) (*CreateTokenPolicyResult, error)
}

type createTokenPolicyService struct {
	tokenPolicyRepo repo.TokenPolicyRepository
	poolRepo        repo.PoolRepository
	signingKeyRepo  repo.SigningKeyRepository
	jwkSetStore     jwk.JWKSetStore
	logger          logger.Logger
}

func NewCreateTokenPolicyService(
	tokenPolicyRepo repo.TokenPolicyRepository,
	poolRepo repo.PoolRepository,
	signingKeyRepo repo.SigningKeyRepository,
	jwkSetStore jwk.JWKSetStore,
	logger logger.Logger,
) CreateTokenPolicyService {
	return &createTokenPolicyService{
		tokenPolicyRepo: tokenPolicyRepo,
		poolRepo:        poolRepo,
		signingKeyRepo:  signingKeyRepo,
		jwkSetStore:     jwkSetStore,
		logger:          logger,
	}
}

func (s *createTokenPolicyService) Execute(ctx context.Context, cmd CreateTokenPolicyCmd) (*CreateTokenPolicyResult, error) {
	log := s.logger.WithContext(ctx)
	log.Info().
		Str("pool_id", cmd.PoolID.String()).
		Str("name", string(cmd.Name)).
		Str("token_type", string(cmd.TokenType)).
		Msg("creating token policy")

	// Find pool by public ID to get internal ID
	poolEntity, err := s.poolRepo.FindByPoolID(ctx, cmd.PoolID)
	if err != nil {
		log.Error().
			Str("pool_id", cmd.PoolID.String()).
			Err(err).
			Msg("failed to find pool")
		return nil, merr.New(merr.ErrNotFound, "pool not found", err)
	}
	if poolEntity == nil {
		log.Warn().
			Str("pool_id", cmd.PoolID.String()).
			Msg("pool not found")
		return nil, merr.New(merr.ErrNotFound, "pool not found", nil)
	}

	// Verify signing key exists
	key, err := s.signingKeyRepo.FindByKeyID(ctx, cmd.KeyID)
	if err != nil {
		log.Error().
			Str("key_id", cmd.KeyID.String()).
			Err(err).
			Msg("failed to find signing key")
		return nil, merr.New(merr.ErrInternal, "failed to find signing key", err)
	}
	if key == nil {
		log.Warn().
			Str("key_id", cmd.KeyID.String()).
			Msg("signing key not found")
		return nil, merr.New(merr.ErrNotFound, "signing key not found", nil)
	}

	now := time.Now()

	policyID, err := tokenpolicy.NewTokenPolicyID(ulid.Make().String())
	if err != nil {
		log.Error().
			Err(err).
			Msg("failed to create token policy ID")
		return nil, merr.New(merr.ErrInternal, "failed to create token policy ID", err)
	}

	policy := tokenpolicy.NewTokenPolicy(
		nil,
		policyID,
		*poolEntity.ID(),
		cmd.Name,
		cmd.TokenType,
		cmd.Audiences,
		cmd.Duration,
		cmd.KeyID,
		now,
		now,
	)

	createdPolicy, err := s.tokenPolicyRepo.Create(ctx, policy)
	if err != nil {
		log.Error().
			Str("pool_id", cmd.PoolID.String()).
			Err(err).
			Msg("failed to create token policy")
		return nil, merr.New(merr.ErrInternal, "failed to create token policy", err)
	}

	// Delete existing JWK Set to force rebuild
	if err := s.jwkSetStore.DeleteByPoolID(ctx, poolEntity.PoolID()); err != nil {
		log.Warn().
			Str("pool_id", poolEntity.PoolID().String()).
			Err(err).
			Msg("failed to delete existing JWK set")
	}

	log.Info().
		Str("policy_id", createdPolicy.PolicyID().String()).
		Str("pool_id", poolEntity.PoolID().String()).
		Msg("token policy created")

	return &CreateTokenPolicyResult{
		PolicyID: createdPolicy.PolicyID(),
	}, nil
}
