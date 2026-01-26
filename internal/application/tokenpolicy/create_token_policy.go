package tokenpolicy

import (
	"context"
	"time"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/port/jwk"
	"github.com/mandacode-com/mandacode-idp/internal/port/logger"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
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

var _ CreateTokenPolicyService = (*createTokenPolicyService)(nil)

func (s *createTokenPolicyService) Execute(ctx context.Context, cmd CreateTokenPolicyCmd) (*CreateTokenPolicyResult, error) {
	log := s.logger.WithContext(ctx)
	log.Info("creating token policy",
		logger.String("pool_id", cmd.PoolID.String()),
		logger.String("name", string(cmd.Name)),
		logger.String("token_type", string(cmd.TokenType)),
	)

	// Find pool by public ID to get internal ID
	poolEntity, err := s.poolRepo.FindByPoolID(ctx, cmd.PoolID)
	if err != nil {
		log.Error("failed to find pool", logger.String("pool_id", cmd.PoolID.String()), logger.Err(err))
		return nil, merr.New(merr.ErrNotFound, "pool not found", err)
	}
	if poolEntity == nil {
		log.Warn("pool not found", logger.String("pool_id", cmd.PoolID.String()))
		return nil, merr.New(merr.ErrNotFound, "pool not found", nil)
	}

	// Verify signing key exists
	key, err := s.signingKeyRepo.Find(ctx, cmd.KeyID)
	if err != nil {
		log.Error("failed to find signing key", logger.String("key_id", cmd.KeyID.String()), logger.Err(err))
		return nil, merr.New(merr.ErrInternalServerError, "failed to find signing key", err)
	}
	if key == nil {
		log.Warn("signing key not found", logger.String("key_id", cmd.KeyID.String()))
		return nil, merr.New(merr.ErrNotFound, "signing key not found", nil)
	}

	now := time.Now()

	internalID, err := tokenpolicy.NewTokenPolicyInternalID(ulid.Make().String())
	if err != nil {
		log.Error("failed to create token policy internal ID", logger.Err(err))
		return nil, merr.New(merr.ErrInternalServerError, "failed to create token policy internal ID", err)
	}
	policyID, err := tokenpolicy.NewTokenPolicyID(ulid.Make().String())
	if err != nil {
		log.Error("failed to create token policy ID", logger.Err(err))
		return nil, merr.New(merr.ErrInternalServerError, "failed to create token policy ID", err)
	}

	policy := tokenpolicy.NewTokenPolicy(
		internalID,
		policyID,
		poolEntity.InternalID(),
		cmd.Name,
		cmd.TokenType,
		cmd.Audiences,
		cmd.Duration,
		now,
		now,
	)

	// Assign signing key
	policy.SetCurrentKeyID(cmd.KeyID)

	if err := s.tokenPolicyRepo.Create(ctx, policy); err != nil {
		log.Error("failed to create token policy", logger.String("pool_id", cmd.PoolID.String()), logger.Err(err))
		return nil, merr.New(merr.ErrInternalServerError, "failed to create token policy", err)
	}

	// Delete existing JWK Set to force rebuild
	if err := s.jwkSetStore.DeleteByPoolID(ctx, poolEntity.PoolID()); err != nil {
		log.Warn("failed to delete existing JWK set", logger.String("pool_id", poolEntity.PoolID().String()), logger.Err(err))
	}

	log.Info("token policy created",
		logger.String("policy_id", policyID.String()),
		logger.String("pool_id", poolEntity.PoolID().String()),
	)

	return &CreateTokenPolicyResult{
		PolicyID: policyID,
	}, nil
}
