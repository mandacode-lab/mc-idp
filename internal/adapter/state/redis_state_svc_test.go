package state

import (
	"context"
	"testing"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/adapter/cache"
	sharedval "github.com/mandacode-com/mandacode-idp/internal/domain/shared_val"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)


func TestRedisStateSvc_GenerateState(t *testing.T) {
	cacheStore := cache.NewMemoryCache(out.CacheConfig{
		DefaultExpiration: 5 * time.Minute,
		KeyPrefix:         "test:",
	})
	service := NewRedisStateService(cacheStore)
	ctx := context.Background()

	stateCtx := out.StateContext{
		ClientAppID: sharedval.NewSSAMClientID("app_test123"),
		Provider:    sharedval.ProviderGoogle,
	}

	// Generate state with context
	state, err := service.GenerateState(ctx, stateCtx)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if len(state) != 64 {
		t.Fatalf("Expected state length 64, got %d", len(state))
	}

	// Test valid context validation
	if !service.ValidateState(ctx, state, stateCtx) {
		t.Fatal("Expected state to be valid with matching context")
	}
}

func TestRedisStateSvc_ValidateState_Mismatch(t *testing.T) {
	cacheStore := cache.NewMemoryCache(out.CacheConfig{
		DefaultExpiration: 5 * time.Minute,
		KeyPrefix:         "test:",
	})
	service := NewRedisStateService(cacheStore)
	ctx := context.Background()

	originalCtx := out.StateContext{
		ClientAppID: sharedval.NewSSAMClientID("app_test123"),
		Provider:    sharedval.ProviderGoogle,
	}

	state, err := service.GenerateStateWithContext(ctx, originalCtx)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Test different ClientAppID
	differentClient := out.StateContext{
		ClientAppID: sharedval.NewSSAMClientID("app_different"),
		Provider:    sharedval.ProviderGoogle,
	}
	if service.ValidateState(ctx, state, differentClient) {
		t.Fatal("Expected validation to fail with different ClientAppID")
	}

	// Generate new state for next test
	state2, err := service.GenerateStateWithContext(ctx, originalCtx)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Test different Provider
	differentProvider := out.StateContext{
		ClientAppID: sharedval.NewSSAMClientID("app_test123"),
		Provider:    sharedval.ProviderApple,
	}
	if service.ValidateState(ctx, state2, differentProvider) {
		t.Fatal("Expected validation to fail with different Provider")
	}
}

func TestRedisStateSvc_OneTimeUse(t *testing.T) {
	cacheStore := cache.NewMemoryCache(out.CacheConfig{
		DefaultExpiration: 5 * time.Minute,
		KeyPrefix:         "test:",
	})
	service := NewRedisStateService(cacheStore)
	ctx := context.Background()

	stateCtx := out.StateContext{
		ClientAppID: sharedval.NewSSAMClientID("app_test123"),
		Provider:    sharedval.ProviderGoogle,
	}

	// Generate state with context
	state, err := service.GenerateState(ctx, stateCtx)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// First validation should succeed
	if !service.ValidateState(ctx, state, stateCtx) {
		t.Fatal("Expected first validation to succeed")
	}

	// Second validation should fail (one-time use)
	if service.ValidateStateWithContext(ctx, state, stateCtx) {
		t.Fatal("Expected second validation to fail (one-time use)")
	}
}