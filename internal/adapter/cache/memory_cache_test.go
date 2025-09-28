package cache

import (
	"context"
	"testing"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

func TestMemoryCache_BasicOperations(t *testing.T) {
	config := out.CacheConfig{
		DefaultExpiration: 5 * time.Minute,
		KeyPrefix:         "test:",
	}
	cache := NewMemoryCache(config)
	defer func() {
		if err := cache.(*MemoryCache).Close(); err != nil {
			t.Logf("Failed to close cache: %v", err)
		}
	}()

	ctx := context.Background()
	key := "test-key"
	value := []byte("test-value")

	// Test Set and Get
	err := cache.Set(ctx, key, value)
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

func TestMemoryCache_Expiration(t *testing.T) {
	config := out.CacheConfig{
		DefaultExpiration: 100 * time.Millisecond,
		KeyPrefix:         "expire:",
	}
	cache := NewMemoryCache(config)
	defer func() {
		if err := cache.(*MemoryCache).Close(); err != nil {
			t.Logf("Failed to close cache: %v", err)
		}
	}()

	ctx := context.Background()
	key := "expire-key"
	value := []byte("expire-value")

	// Set value
	err := cache.Set(ctx, key, value)
	if err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	// Value should exist immediately
	exists, err := cache.Exists(ctx, key)
	if err != nil || !exists {
		t.Fatal("Key should exist immediately after set")
	}

	// Wait for expiration
	time.Sleep(150 * time.Millisecond)

	// Value should be expired
	retrieved, err := cache.Get(ctx, key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if retrieved != nil {
		t.Error("Key should have expired")
	}
}

func TestMemoryCache_EmptyKey(t *testing.T) {
	config := out.CacheConfig{
		DefaultExpiration: 5 * time.Minute,
		KeyPrefix:         "empty:",
	}
	cache := NewMemoryCache(config)
	defer func() {
		if err := cache.(*MemoryCache).Close(); err != nil {
			t.Logf("Failed to close cache: %v", err)
		}
	}()

	ctx := context.Background()
	value := []byte("test-value")

	// Test empty key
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
