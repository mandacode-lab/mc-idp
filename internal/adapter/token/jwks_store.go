package token

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	tokenport "github.com/mandacode-com/mandacode-idp/internal/port/token"
)

// JWKSStore implements tokenport.JWKSStore using in-memory cache.
type JWKSStore struct {
	// poolID -> keyID -> JWK
	cache map[pool.PoolID]map[signingkey.KeyID]*tokenport.JWK
	mu    sync.RWMutex
	ttl   time.Duration
}

// NewJWKSStore creates a new in-memory JWKS store.
func NewJWKSStore(ttl time.Duration) *JWKSStore {
	return &JWKSStore{
		cache: make(map[pool.PoolID]map[signingkey.KeyID]*tokenport.JWK),
		ttl:   ttl,
	}
}

// Ensure JWKSStore implements tokenport.JWKSStore.
var _ tokenport.JWKSStore = (*JWKSStore)(nil)

// Store stores a JWK for the given pool and key ID.
func (s *JWKSStore) Store(
	ctx context.Context,
	poolID pool.PoolID,
	keyID signingkey.KeyID,
	jwk *tokenport.JWK,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.cache[poolID]; !ok {
		s.cache[poolID] = make(map[signingkey.KeyID]*tokenport.JWK)
	}

	s.cache[poolID][keyID] = jwk
	return nil
}

// Find retrieves JWKs for the given pool.
// If keyID is nil, returns all JWKs for the pool.
// If keyID is provided, returns only that specific JWK.
func (s *JWKSStore) Find(
	ctx context.Context,
	poolID pool.PoolID,
	keyID *signingkey.KeyID,
) ([]tokenport.JWK, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	poolCache, ok := s.cache[poolID]
	if !ok {
		return []tokenport.JWK{}, nil
	}

	if keyID != nil {
		jwk, ok := poolCache[*keyID]
		if !ok {
			return []tokenport.JWK{}, nil
		}
		return []tokenport.JWK{*jwk}, nil
	}

	// Return all JWKs for the pool
	result := make([]tokenport.JWK, 0, len(poolCache))
	for _, jwk := range poolCache {
		result = append(result, *jwk)
	}

	return result, nil
}

// Delete removes a JWK from the store.
func (s *JWKSStore) Delete(
	ctx context.Context,
	poolID pool.PoolID,
	keyID *signingkey.KeyID,
) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if keyID == nil {
		return fmt.Errorf("keyID cannot be nil")
	}

	poolCache, ok := s.cache[poolID]
	if !ok {
		return nil
	}

	delete(poolCache, *keyID)
	return nil
}
