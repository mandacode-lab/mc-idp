package state

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"time"

	sharedval "github.com/mandacode-com/mandacode-idp/internal/domain/shared_val"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

type StateData struct {
	ClientAppID sharedval.SSAMClientID `json:"client_app_id"`
	Provider    sharedval.Provider     `json:"provider"`
	CreatedAt   time.Time              `json:"created_at"`
	Nonce       string                 `json:"nonce"`
}

type RedisStateService struct {
	cache out.CacheStore
}

func NewRedisStateService(cache out.CacheStore) out.StateService {
	return &RedisStateService{
		cache: cache,
	}
}


func (s *RedisStateService) GenerateState(ctx context.Context, stateCtx out.StateContext) (string, error) {
	// Generate 32 bytes of random data for state
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	state := hex.EncodeToString(bytes)

	// Generate nonce for additional entropy
	nonce, err := s.generateNonce()
	if err != nil {
		return "", err
	}

	// Create state data with context
	stateData := StateData{
		ClientAppID: stateCtx.ClientAppID,
		Provider:    stateCtx.Provider,
		CreatedAt:   time.Now().UTC(),
		Nonce:       nonce,
	}

	// Marshal state data to JSON
	stateDataBytes, err := json.Marshal(stateData)
	if err != nil {
		return "", err
	}

	// Store state data in cache with TTL
	if err := s.cache.Set(ctx, s.stateKey(state), stateDataBytes); err != nil {
		return "", err
	}

	return state, nil
}

func (s *RedisStateService) ValidateState(ctx context.Context, state string, stateCtx out.StateContext) bool {
	key := s.stateKey(state)

	// Get state data from cache
	stateDataBytes, err := s.cache.Get(ctx, key)
	if err != nil || stateDataBytes == nil {
		return false
	}

	// Unmarshal state data
	var stateData StateData
	if err := json.Unmarshal(stateDataBytes, &stateData); err != nil {
		// Delete corrupted state
		s.cache.Del(ctx, key)
		return false
	}

	// Validate context matching
	if !s.validateContext(stateData, stateCtx) {
		// Delete mismatched state
		s.cache.Del(ctx, key)
		return false
	}

	// Validate timestamp (additional check beyond TTL)
	if time.Since(stateData.CreatedAt) > 15*time.Minute {
		// Delete expired state
		s.cache.Del(ctx, key)
		return false
	}

	// Delete state after successful validation (one-time use)
	if err := s.cache.Del(ctx, key); err != nil {
		return false
	}

	return true
}

func (s *RedisStateService) validateContext(stored StateData, provided out.StateContext) bool {
	// Validate ClientAppID
	if stored.ClientAppID.String() != provided.ClientAppID.String() {
		return false
	}

	// Validate Provider
	if stored.Provider.String() != provided.Provider.String() {
		return false
	}

	return true
}

func (s *RedisStateService) generateNonce() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func (s *RedisStateService) stateKey(state string) string {
	return "oauth_state:" + state
}
