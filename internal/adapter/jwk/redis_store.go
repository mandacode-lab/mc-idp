package jwk

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/config"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	redisinfra "github.com/mandacode-com/mandacode-idp/internal/infra/redis"
	jwkport "github.com/mandacode-com/mandacode-idp/internal/port/jwk"
	"github.com/redis/go-redis/v9"
)

// redisJWKSetStore implements jwkport.JWKSetStore using Redis.
type redisJWKSetStore struct {
	client *redis.Client
	ttl    time.Duration
}

func NewRedisJWKSetStore(client *redisinfra.Client, cfg config.JWK) jwkport.JWKSetStore {
	return &redisJWKSetStore{
		client: client.Client,
		ttl:    cfg.TTL,
	}
}

func (s *redisJWKSetStore) Save(ctx context.Context, jwkSet *jwkport.JWKSet) error {
	key := s.key(jwkSet.PoolID)

	data, err := s.serialize(jwkSet)
	if err != nil {
		return fmt.Errorf("failed to serialize jwk set: %w", err)
	}

	// No expiration (0 means no TTL)
	if err := s.client.Set(ctx, key, data, 0).Err(); err != nil {
		return fmt.Errorf("failed to store jwk set: %w", err)
	}

	return nil
}

func (s *redisJWKSetStore) GetByPoolID(ctx context.Context, poolID pool.PoolID) (*jwkport.JWKSet, error) {
	key := s.key(poolID)

	data, err := s.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get jwk set: %w", err)
	}

	return s.deserialize(data, poolID)
}

func (s *redisJWKSetStore) DeleteByPoolID(ctx context.Context, poolID pool.PoolID) error {
	key := s.key(poolID)
	if err := s.client.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("failed to delete jwk set: %w", err)
	}
	return nil
}

func (s *redisJWKSetStore) key(poolID pool.PoolID) string {
	return fmt.Sprintf("jwks:%s", poolID.String())
}

// redisJWK is the internal representation for JSON serialization.
type redisJWK struct {
	Kty    string   `json:"kty"`
	Use    string   `json:"use,omitempty"`
	Kid    string   `json:"kid,omitempty"`
	Alg    string   `json:"alg,omitempty"`
	N      string   `json:"n,omitempty"`
	E      string   `json:"e,omitempty"`
	Crv    string   `json:"crv,omitempty"`
	X      string   `json:"x,omitempty"`
	Y      string   `json:"y,omitempty"`
	KeyOps []string `json:"key_ops,omitempty"`
}

type redisJWKSet struct {
	Keys      []redisJWK `json:"keys"`
	CreatedAt int64      `json:"created_at"`
}

func (s *redisJWKSetStore) serialize(jwkSet *jwkport.JWKSet) ([]byte, error) {
	keys := make([]redisJWK, len(jwkSet.Keys))
	for i, k := range jwkSet.Keys {
		keys[i] = redisJWK{
			Kty:    k.Kty,
			Use:    k.Use,
			Kid:    k.Kid.String(),
			Alg:    k.Alg.String(),
			N:      k.N,
			E:      k.E,
			Crv:    k.Crv,
			X:      k.X,
			Y:      k.Y,
			KeyOps: k.KeyOps,
		}
	}

	rs := &redisJWKSet{
		Keys:      keys,
		CreatedAt: jwkSet.CreatedAt.Unix(),
	}

	return json.Marshal(rs)
}

func (s *redisJWKSetStore) deserialize(data []byte, poolID pool.PoolID) (*jwkport.JWKSet, error) {
	var rs redisJWKSet
	if err := json.Unmarshal(data, &rs); err != nil {
		return nil, fmt.Errorf("failed to deserialize jwk set: %w", err)
	}

	keys := make([]jwkport.JWK, len(rs.Keys))
	for i, k := range rs.Keys {
		kid, err := signingkey.NewKeyID(k.Kid)
		if err != nil {
			return nil, fmt.Errorf("invalid key id: %w", err)
		}

		alg, err := signingkey.NewKeyAlgorithm(k.Alg)
		if err != nil {
			return nil, fmt.Errorf("invalid algorithm: %w", err)
		}

		keys[i] = jwkport.JWK{
			Kty:    k.Kty,
			Use:    k.Use,
			Kid:    kid,
			Alg:    alg,
			N:      k.N,
			E:      k.E,
			Crv:    k.Crv,
			X:      k.X,
			Y:      k.Y,
			KeyOps: k.KeyOps,
		}
	}

	return &jwkport.JWKSet{
		PoolID:    poolID,
		Keys:      keys,
		CreatedAt: time.Unix(rs.CreatedAt, 0),
	}, nil
}
