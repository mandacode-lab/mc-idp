package token

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	tokenport "github.com/mandacode-com/mandacode-idp/internal/port/token"
	"github.com/redis/go-redis/v9"
)

// JWKStore implements tokenport.JWKStore using Redis.
type JWKStore struct {
	client *redis.Client
}

// NewJWKStore creates a new Redis JWK store.
func NewJWKStore(client *redis.Client) *JWKStore {
	return &JWKStore{
		client: client,
	}
}

// Ensure JWKStore implements tokenport.JWKStore.
var _ tokenport.JWKStore = (*JWKStore)(nil)

// Set stores JWKS for a pool in Redis.
func (s *JWKStore) Set(ctx context.Context, poolID pool.PoolID, jwks []tokenport.JWK) error {
	data, err := json.Marshal(jwks)
	if err != nil {
		return fmt.Errorf("failed to serialize JWKS: %w", err)
	}

	key := s.key(poolID)
	if err := s.client.Set(ctx, key, data, 0).Err(); err != nil {
		return fmt.Errorf("failed to store JWKS: %w", err)
	}

	return nil
}

// Get retrieves JWKS for a pool from Redis.
func (s *JWKStore) Get(ctx context.Context, poolID pool.PoolID) ([]tokenport.JWK, error) {
	key := s.key(poolID)

	data, err := s.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get JWKS: %w", err)
	}

	var jwks []tokenport.JWK
	if err := json.Unmarshal(data, &jwks); err != nil {
		return nil, fmt.Errorf("failed to deserialize JWKS: %w", err)
	}

	return jwks, nil
}

// Del removes JWKS for a pool from Redis.
func (s *JWKStore) Del(ctx context.Context, poolID pool.PoolID) error {
	key := s.key(poolID)
	if err := s.client.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("failed to delete JWKS: %w", err)
	}

	return nil
}

// key generates the Redis key for a pool's JWKS.
func (s *JWKStore) key(poolID pool.PoolID) string {
	return fmt.Sprintf("jwks:%s", poolID.String())
}
