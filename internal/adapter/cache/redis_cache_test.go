package cache

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/infra/redis"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

func TestRedisCacheStore_Integration(t *testing.T) {
	// Skip if Redis is not available
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "redis://localhost:6379"
	}

	client, err := redis.NewClientFromURL(context.Background(), redisURL)
	if err != nil {
		t.Skipf("Redis not available: %v", err)
		return
	}
	defer func() {
		if err := client.Close(); err != nil {
			t.Logf("Failed to close client: %v", err)
		}
	}()

	// Ping to ensure connection
	if err := client.Ping(context.Background()).Err(); err != nil {
		t.Skipf("Redis not responding: %v", err)
		return
	}

	config := out.CacheConfig{
		DefaultExpiration: 1 * time.Second, // Short expiration for test
		KeyPrefix:         "test_cache:",
	}
	cache := NewRedisCacheStore(client, config)

	ctx := context.Background()
	key := "integration-test-key"
	value := []byte("integration-test-value")

	// Clean up before and after
	_ = cache.Del(ctx, key)
	defer func() {
		if err := cache.Del(ctx, key); err != nil {
			t.Logf("Failed to delete key: %v", err)
		}
	}()

	// Test Set and Get
	err = cache.Set(ctx, key, value)
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	retrieved, err := cache.Get(ctx, key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if string(retrieved) != string(value) {
		t.Errorf("Expected %s, got %s", value, retrieved)
	}

	// Test Exists
	exists, err := cache.Exists(ctx, key)
	if err != nil {
		t.Fatalf("Exists failed: %v", err)
	}
	if !exists {
		t.Error("Key should exist")
	}

	// Test Del
	err = cache.Del(ctx, key)
	if err != nil {
		t.Fatalf("Del failed: %v", err)
	}

	// Test key no longer exists
	retrieved, err = cache.Get(ctx, key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if retrieved != nil {
		t.Error("Key should not exist after deletion")
	}
}

func TestRedisCacheStore_EmptyKey(t *testing.T) {
	// This test doesn't need actual Redis, just test validation
	config := out.CacheConfig{
		DefaultExpiration: 5 * time.Minute,
		KeyPrefix:         "empty:",
	}

	// Use a nil client since we're only testing validation
	cache := &RedisCacheStore{
		client: nil,
		config: config,
	}

	ctx := context.Background()
	value := []byte("test-value")

	// Test empty key validation
	err := cache.Set(ctx, "", value)
	if err == nil {
		t.Error("Set with empty key should fail")
	}

	_, err = cache.Get(ctx, "")
	if err == nil {
		t.Error("Get with empty key should fail")
	}

	err = cache.Del(ctx, "")
	if err == nil {
		t.Error("Del with empty key should fail")
	}

	_, err = cache.Exists(ctx, "")
	if err == nil {
		t.Error("Exists with empty key should fail")
	}
}
