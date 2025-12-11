package cache

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/port/out"
	"github.com/redis/go-redis/v9"
)

// RedisCacheStore provides Redis-based caching implementation
type RedisCacheStore struct {
	client redis.UniversalClient
	config out.CacheConfig
}

// NewRedisCacheStore creates a new Redis cache store
func NewRedisCacheStore(client redis.UniversalClient, config out.CacheConfig) out.CacheStore {
	return &RedisCacheStore{
		client: client,
		config: config,
	}
}

// Get retrieves a value by key
func (r *RedisCacheStore) Get(ctx context.Context, key string) ([]byte, error) {
	if key == "" {
		return nil, errors.New("key cannot be empty")
	}

	fullKey := r.config.KeyPrefix + key
	result, err := r.client.Get(ctx, fullKey).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil // Key doesn't exist (cache miss)
		}
		return nil, err
	}
	return []byte(result), nil
}

// Set stores a value with key using configured expiration
func (r *RedisCacheStore) Set(ctx context.Context, key string, value []byte) error {
	if key == "" {
		return errors.New("key cannot be empty")
	}

	if value == nil {
		return errors.New("value cannot be nil")
	}

	fullKey := r.config.KeyPrefix + key
	return r.client.Set(ctx, fullKey, value, r.config.DefaultExpiration).Err()
}

// Del deletes a key
func (r *RedisCacheStore) Del(ctx context.Context, key string) error {
	if key == "" {
		return errors.New("key cannot be empty")
	}

	fullKey := r.config.KeyPrefix + key
	return r.client.Del(ctx, fullKey).Err()
}

// Exists checks if a key exists
func (r *RedisCacheStore) Exists(ctx context.Context, key string) (bool, error) {
	if key == "" {
		return false, errors.New("key cannot be empty")
	}

	fullKey := r.config.KeyPrefix + key
	count, err := r.client.Exists(ctx, fullKey).Result()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
