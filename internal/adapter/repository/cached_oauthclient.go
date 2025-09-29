package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/mandacode-com/mandacode-idp/internal/domain/entity"
	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

const (
	cacheKeyPrefixID       = "oauth_client:id:"
	cacheKeyPrefixPublicID = "oauth_client:public_id:"
	cacheKeyPrefixApp      = "oauth_client:app:"
)

// Cache key generation functions for consistency
func generateIDCacheKey(id vo.OAuthClientID) string {
	return fmt.Sprintf("%s%d", cacheKeyPrefixID, id.Value())
}

func generatePublicIDCacheKey(publicID vo.OAuthClientPublicID) string {
	return fmt.Sprintf("%s%s", cacheKeyPrefixPublicID, publicID.String())
}

func generateAppCacheKey(clientAppID string, provider vo.Provider) string {
	return fmt.Sprintf("%s%s:provider:%s", cacheKeyPrefixApp, clientAppID, string(provider))
}

// CachedOAuthClient represents an OAuth client for caching purposes
type CachedOAuthClient struct {
	ID                   int64     `json:"id"`
	PublicID             string    `json:"public_id"`
	SSAMClientID         string    `json:"ssam_client_id"`
	Provider             string    `json:"provider"`
	OAuthClientID        string    `json:"oauth_client_id"`
	OAuthSecretEncrypted string    `json:"oauth_secret_encrypted"`
	OAuthSecretNonce     string    `json:"oauth_secret_nonce"`
	EncryptionKeyVersion string    `json:"encryption_key_version"`
	RedirectURI          string    `json:"redirect_uri"`
	Scopes               []string  `json:"scopes"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

// toCachedOAuthClient converts a domain OAuth client to a cached representation
func toCachedOAuthClient(client *entity.OAuthClient) *CachedOAuthClient {
	if client == nil {
		return nil
	}

	return &CachedOAuthClient{
		ID:                   client.ID().Value(),
		PublicID:             client.PublicID().String(),
		SSAMClientID:         client.SSAMClientID(),
		Provider:             string(client.Provider()),
		OAuthClientID:        client.OAuthClientID(),
		OAuthSecretEncrypted: client.OAuthSecretEncrypted(),
		OAuthSecretNonce:     client.OAuthSecretNonce(),
		EncryptionKeyVersion: client.EncryptionKeyVersion(),
		RedirectURI:          client.RedirectURI(),
		Scopes:               client.Scopes(),
		CreatedAt:            client.CreatedAt(),
		UpdatedAt:            client.UpdatedAt(),
	}
}

// toDomainOAuthClient converts a cached representation back to a domain OAuth client
func (c *CachedOAuthClient) toDomainOAuthClient() (*entity.OAuthClient, error) {
	if c == nil {
		return nil, nil
	}

	// Parse public ID UUID
	publicUUID, err := uuid.Parse(c.PublicID)
	if err != nil {
		return nil, fmt.Errorf("parsing public ID: %w", err)
	}

	return entity.NewOAuthClient(
		vo.NewOAuthClientID(c.ID),
		vo.NewOAuthClientPublicID(publicUUID),
		c.SSAMClientID,
		vo.Provider(c.Provider),
		c.OAuthClientID,
		c.OAuthSecretEncrypted,
		c.OAuthSecretNonce,
		c.EncryptionKeyVersion,
		c.RedirectURI,
		c.Scopes,
		c.CreatedAt,
		c.UpdatedAt,
	), nil
}

// CachedOAuthClientQueryRepository wraps an OAuthClientQueryRepository with caching
type CachedOAuthClientQueryRepository struct {
	repo  out.OAuthClientQueryRepository
	cache out.CacheStore
}

// NewCachedOAuthClientQueryRepository creates a new cached OAuth client query repository
func NewCachedOAuthClientQueryRepository(repo out.OAuthClientQueryRepository, cache out.CacheStore) out.OAuthClientQueryRepository {
	return &CachedOAuthClientQueryRepository{
		repo:  repo,
		cache: cache,
	}
}

// FindByID finds an OAuth client by ID with caching
func (r *CachedOAuthClientQueryRepository) FindByID(ctx context.Context, id vo.OAuthClientID) (*entity.OAuthClient, error) {
	cacheKey := generateIDCacheKey(id)

	// Try cache first
	cached, err := r.cache.Get(ctx, cacheKey)
	if err != nil {
		// Log error but continue to database
	} else if cached != nil {
		var cachedClient CachedOAuthClient
		if err := json.Unmarshal(cached, &cachedClient); err == nil {
			if client, err := cachedClient.toDomainOAuthClient(); err == nil && client != nil {
				return client, nil
			}
		}
		// Invalid cache data, remove it
		_ = r.cache.Del(ctx, cacheKey)
	}

	// Fetch from database
	client, err := r.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Cache the result
	if client != nil {
		_ = r.cacheClientAllKeys(ctx, client)
	}

	return client, nil
}

// FindByPublicID finds an OAuth client by public ID with caching
func (r *CachedOAuthClientQueryRepository) FindByPublicID(ctx context.Context, publicID vo.OAuthClientPublicID) (*entity.OAuthClient, error) {
	cacheKey := generatePublicIDCacheKey(publicID)

	// Try cache first
	cached, err := r.cache.Get(ctx, cacheKey)
	if err != nil {
		// Log error but continue to database
	} else if cached != nil {
		var cachedClient CachedOAuthClient
		if err := json.Unmarshal(cached, &cachedClient); err == nil {
			if client, err := cachedClient.toDomainOAuthClient(); err == nil && client != nil {
				return client, nil
			}
		}
		// Invalid cache data, remove it
		_ = r.cache.Del(ctx, cacheKey)
	}

	// Cache miss, fetch from underlying repository
	client, err := r.repo.FindByPublicID(ctx, publicID)
	if err != nil {
		return nil, err
	}

	// Cache the result
	if client != nil {
		_ = r.cacheClientAllKeys(ctx, client)
	}

	return client, nil
}

func (r *CachedOAuthClientQueryRepository) FindByClientAppIDAndProvider(ctx context.Context, clientAppID string, provider vo.Provider) (*entity.OAuthClient, error) {
	cacheKey := generateAppCacheKey(clientAppID, provider)

	// Try cache first
	cached, err := r.cache.Get(ctx, cacheKey)
	if err != nil {
		// Log error but continue to database
	} else if cached != nil {
		var cachedClient CachedOAuthClient
		if err := json.Unmarshal(cached, &cachedClient); err == nil {
			if client, err := cachedClient.toDomainOAuthClient(); err == nil && client != nil {
				return client, nil
			}
		}
		// Invalid cache data, remove it
		_ = r.cache.Del(ctx, cacheKey)
	}

	// Fetch from database
	client, err := r.repo.FindByClientAppIDAndProvider(ctx, clientAppID, provider)
	if err != nil {
		return nil, err
	}

	// Cache the result
	if client != nil {
		_ = r.cacheClientAllKeys(ctx, client)
	}

	return client, nil
}

// List delegates to the underlying repository (no caching for list operations)
func (r *CachedOAuthClientQueryRepository) List(ctx context.Context, filter *out.OAuthClientListFilter, options *out.OAuthClientListOptions) ([]*entity.OAuthClient, int, error) {
	return r.repo.List(ctx, filter, options)
}

// CachedOAuthClientRepository wraps an OAuthClientRepository with cache invalidation
type CachedOAuthClientRepository struct {
	repo  out.OAuthClientRepository
	cache out.CacheStore
}

// NewCachedOAuthClientRepository creates a new cached OAuth client repository
func NewCachedOAuthClientRepository(repo out.OAuthClientRepository, cache out.CacheStore) out.OAuthClientRepository {
	return &CachedOAuthClientRepository{
		repo:  repo,
		cache: cache,
	}
}

// Create creates an OAuth client and caches it
func (r *CachedOAuthClientRepository) Create(ctx context.Context, tx out.Tx, client *entity.OAuthClient) (*entity.OAuthClient, error) {
	created, err := r.repo.Create(ctx, tx, client)
	if err != nil {
		return nil, err
	}

	// Cache the created client with all keys
	if created != nil {
		_ = r.cacheClientAllKeys(ctx, created)
	}

	return created, nil
}

// Update updates an OAuth client and refreshes cache
func (r *CachedOAuthClientRepository) Update(ctx context.Context, tx out.Tx, client *entity.OAuthClient) error {
	err := r.repo.Update(ctx, tx, client)
	if err != nil {
		return err
	}

	// Invalidate old cache entries and cache the updated client
	_ = r.invalidateAllKeys(ctx, client)
	_ = r.cacheClientAllKeys(ctx, client)

	return nil
}

// Delete deletes an OAuth client and invalidates cache
func (r *CachedOAuthClientRepository) Delete(ctx context.Context, tx out.Tx, client *entity.OAuthClient) error {
	err := r.repo.Delete(ctx, tx, client)
	if err != nil {
		return err
	}

	// Invalidate all cache entries for this client
	_ = r.invalidateAllKeys(ctx, client)

	return nil
}

// cacheClientAllKeys caches an OAuth client with all possible keys for consistency
func (r *CachedOAuthClientRepository) cacheClientAllKeys(ctx context.Context, client *entity.OAuthClient) error {
	if client == nil {
		return nil
	}

	cachedClient := toCachedOAuthClient(client)
	data, err := json.Marshal(cachedClient)
	if err != nil {
		return fmt.Errorf("failed to marshal client for caching: %w", err)
	}

	// Cache by all possible keys
	keys := []string{
		generateIDCacheKey(client.ID()),
		generatePublicIDCacheKey(client.PublicID()),
		generateAppCacheKey(client.SSAMClientID(), client.Provider()),
	}

	for _, key := range keys {
		_ = r.cache.Set(ctx, key, data) // Ignore individual cache set errors
	}

	return nil
}

// cacheClientAllKeys for query repository (no error return for consistency)
func (r *CachedOAuthClientQueryRepository) cacheClientAllKeys(ctx context.Context, client *entity.OAuthClient) error {
	if client == nil {
		return nil
	}

	cachedClient := toCachedOAuthClient(client)
	data, err := json.Marshal(cachedClient)
	if err != nil {
		return err
	}

	// Cache by all possible keys
	keys := []string{
		generateIDCacheKey(client.ID()),
		generatePublicIDCacheKey(client.PublicID()),
		generateAppCacheKey(client.SSAMClientID(), client.Provider()),
	}

	for _, key := range keys {
		_ = r.cache.Set(ctx, key, data) // Ignore individual cache set errors
	}

	return nil
}

// invalidateAllKeys invalidates all cache entries for an OAuth client
func (r *CachedOAuthClientRepository) invalidateAllKeys(ctx context.Context, client *entity.OAuthClient) error {
	if client == nil {
		return nil
	}

	// Delete all possible cache keys
	keys := []string{
		generateIDCacheKey(client.ID()),
		generatePublicIDCacheKey(client.PublicID()),
		generateAppCacheKey(client.SSAMClientID(), client.Provider()),
	}

	for _, key := range keys {
		_ = r.cache.Del(ctx, key) // Ignore individual cache deletion errors
	}

	return nil
}
