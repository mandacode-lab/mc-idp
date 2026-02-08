package jwk

import (
	"context"
	"time"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-lab/mc-idp/internal/domain/pool"
	"github.com/mandacode-lab/mc-idp/internal/domain/signingkey"
	jwkport "github.com/mandacode-lab/mc-idp/internal/port/jwk"
	"github.com/mandacode-lab/mc-idp/internal/port/repo"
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
	jwkCacheStore   jwkport.JWKCacheStore
}

func NewGetJWKSetService(
	tokenPolicyRepo repo.TokenPolicyRepository,
	jwkBuilder jwkport.JWKBuilder,
	jwkCacheStore jwkport.JWKCacheStore,
) GetJWKSetService {
	return &getJWKSetService{
		tokenPolicyRepo: tokenPolicyRepo,
		jwkBuilder:      jwkBuilder,
		jwkCacheStore:   jwkCacheStore,
	}
}

func (s *getJWKSetService) Execute(ctx context.Context, cmd GetJWKSetCmd) (*GetJWKSetResult, error) {
	cached, err := s.jwkCacheStore.GetByPoolID(ctx, cmd.PoolID)
	if err != nil {
		return nil, merr.New(merr.ErrInternal, "failed to get cached JWK set", err)
	}
	if cached != nil {
		return &GetJWKSetResult{Keys: cached.Keys}, nil
	}

	jwkSet, err := s.buildAndCacheJWKSet(ctx, cmd.PoolID)
	if err != nil {
		return nil, err
	}

	return &GetJWKSetResult{Keys: jwkSet.Keys}, nil
}

func (s *getJWKSetService) buildAndCacheJWKSet(ctx context.Context, poolID pool.PoolID) (*jwkport.JWKSet, error) {
	policyViews, err := s.tokenPolicyRepo.FindFullByPoolID(ctx, poolID)
	if err != nil {
		return nil, merr.New(merr.ErrInternal, "failed to find token policies", err)
	}

	var signingKeys []*signingkey.SigningKey
	for _, view := range policyViews {
		if view.CurrentSigningKey != nil {
			signingKeys = append(signingKeys, view.CurrentSigningKey)
		}
	}

	jwks, err := s.jwkBuilder.BuildSet(signingKeys)
	if err != nil {
		return nil, merr.New(merr.ErrInternal, "failed to build JWK set", err)
	}

	jwkSet := &jwkport.JWKSet{
		PoolID:    poolID,
		Keys:      jwks,
		CreatedAt: time.Now(),
	}

	if err := s.jwkCacheStore.Save(ctx, jwkSet); err != nil {
		return nil, merr.New(merr.ErrInternal, "failed to cache JWK set", err)
	}

	return jwkSet, nil
}
