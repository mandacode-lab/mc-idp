package jwk

import (
	"context"
	"time"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	jwkport "github.com/mandacode-com/mandacode-idp/internal/port/jwk"
	"github.com/mandacode-com/mandacode-idp/internal/port/logger"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type GetJWKSetCmd struct {
	PoolID pool.PoolID
}

type GetJWKSetResult struct {
	Keys []jwkport.JWK
}

type GetJWKSetService interface {
	Execute(ctx context.Context, cmd GetJWKSetCmd) (*GetJWKSetResult, error)
}

type getJWKSetService struct {
	tokenPolicyRepo repo.TokenPolicyRepository
	jwkBuilder      jwkport.JWKBuilder
	jwkSetStore     jwkport.JWKSetStore
	logger          logger.Logger
}

func NewGetJWKSetService(
	tokenPolicyRepo repo.TokenPolicyRepository,
	jwkBuilder jwkport.JWKBuilder,
	jwkSetStore jwkport.JWKSetStore,
	logger logger.Logger,
) GetJWKSetService {
	return &getJWKSetService{
		tokenPolicyRepo: tokenPolicyRepo,
		jwkBuilder:      jwkBuilder,
		jwkSetStore:     jwkSetStore,
		logger:          logger,
	}
}

var _ GetJWKSetService = (*getJWKSetService)(nil)

func (s *getJWKSetService) Execute(ctx context.Context, cmd GetJWKSetCmd) (*GetJWKSetResult, error) {
	log := s.logger.WithContext(ctx)

	// Try to get from cache first
	cached, err := s.jwkSetStore.GetByPoolID(ctx, cmd.PoolID)
	if err != nil {
		log.Error("failed to get cached JWK set", logger.String("pool_id", cmd.PoolID.String()), logger.Err(err))
		return nil, merr.New(merr.ErrInternalServerError, "failed to get cached JWK set", err)
	}
	if cached != nil {
		log.Debug("JWK set cache hit", logger.String("pool_id", cmd.PoolID.String()), logger.Int("key_count", len(cached.Keys)))
		return &GetJWKSetResult{Keys: cached.Keys}, nil
	}

	log.Debug("JWK set cache miss, building from database", logger.String("pool_id", cmd.PoolID.String()))

	// Cache miss - build from database
	jwkSet, err := s.buildAndCacheJWKSet(ctx, cmd.PoolID)
	if err != nil {
		return nil, err
	}

	return &GetJWKSetResult{Keys: jwkSet.Keys}, nil
}

func (s *getJWKSetService) buildAndCacheJWKSet(ctx context.Context, poolID pool.PoolID) (*jwkport.JWKSet, error) {
	log := s.logger.WithContext(ctx)

	// Get all token policies with signing keys for this pool
	policyViews, err := s.tokenPolicyRepo.FindViewsByPoolID(ctx, poolID)
	if err != nil {
		log.Error("failed to find token policies", logger.String("pool_id", poolID.String()), logger.Err(err))
		return nil, merr.New(merr.ErrInternalServerError, "failed to find token policies", err)
	}

	// Collect all signing keys
	var signingKeys []*signingkey.SigningKey
	for _, view := range policyViews {
		if view.CurrentSigningKey != nil {
			signingKeys = append(signingKeys, view.CurrentSigningKey)
		}
	}

	// Build JWK Set
	jwks, err := s.jwkBuilder.BuildSet(signingKeys)
	if err != nil {
		log.Error("failed to build JWK set", logger.String("pool_id", poolID.String()), logger.Err(err))
		return nil, merr.New(merr.ErrInternalServerError, "failed to build JWK set", err)
	}

	jwkSet := &jwkport.JWKSet{
		PoolID:    poolID,
		Keys:      jwks,
		CreatedAt: time.Now(),
	}

	// Cache the JWK Set
	if err := s.jwkSetStore.Save(ctx, jwkSet); err != nil {
		log.Warn("failed to cache JWK set", logger.String("pool_id", poolID.String()), logger.Err(err))
	} else {
		log.Info("JWK set cached", logger.String("pool_id", poolID.String()), logger.Int("key_count", len(jwks)))
	}

	return jwkSet, nil
}
