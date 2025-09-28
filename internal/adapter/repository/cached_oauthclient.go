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
	cacheKey := fmt.Sprintf("id:%d", id.Value())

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
		r.cache.Del(ctx, cacheKey)
	}

	// Fetch from database
	client, err := r.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Cache the result
	if client != nil {
		cachedClient := toCachedOAuthClient(client)
		if data, err := json.Marshal(cachedClient); err == nil {
			r.cache.Set(ctx, cacheKey, data)
		}
	}

	return client, nil
}

// FindByClientAppIDAndProvider finds an OAuth client by client app ID and provider with caching
func (r *CachedOAuthClientQueryRepository) FindByPublicID(ctx context.Context, publicID vo.OAuthClientPublicID) (*entity.OAuthClient, error) {
	cacheKey := fmt.Sprintf("public_id:%s", publicID.String())

	// Try cache first
	cached, err := r.cache.Get(ctx, cacheKey)
	if err != nil {
		return nil, fmt.Errorf("cache get error: %w", err)
	}

	if cached != nil {
		var cachedClient CachedOAuthClient
		err = json.Unmarshal(cached, &cachedClient)
		if err != nil {
			return nil, fmt.Errorf("unmarshal cached client error: %w", err)
		}

		client, err := cachedClient.toDomainOAuthClient()
		if err != nil {
			return nil, fmt.Errorf("convert cached client to domain error: %w", err)
		}
		return client, nil
	}

	// Cache miss, fetch from underlying repository
	client, err := r.repo.FindByPublicID(ctx, publicID)
	if err != nil {
		return nil, err
	}

	// Cache the result
	cachedClient := toCachedOAuthClient(client)
	cachedData, err := json.Marshal(cachedClient)
	if err != nil {
		return nil, fmt.Errorf("marshal client for cache error: %w", err)
	}

	err = r.cache.Set(ctx, cacheKey, cachedData)
	if err != nil {
		// Log but don't fail the operation
		// logger.Warn("Failed to cache OAuth client", "error", err)
	}

	return client, nil
}

func (r *CachedOAuthClientQueryRepository) FindByClientAppIDAndProvider(ctx context.Context, clientAppID string, provider vo.Provider) (*entity.OAuthClient, error) {
	cacheKey := fmt.Sprintf("app:%s:provider:%s", clientAppID, string(provider))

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
		r.cache.Del(ctx, cacheKey)
	}

	// Fetch from database
	client, err := r.repo.FindByClientAppIDAndProvider(ctx, clientAppID, provider)
	if err != nil {
		return nil, err
	}

	// Cache the result
	if client != nil {
		cachedClient := toCachedOAuthClient(client)
		if data, err := json.Marshal(cachedClient); err == nil {
			r.cache.Set(ctx, cacheKey, data)
		}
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

	// Cache the created client
	if created != nil {
		_ = r.cacheClient(ctx, created)
	}

	return created, nil
}

// Update updates an OAuth client and invalidates cache
func (r *CachedOAuthClientRepository) Update(ctx context.Context, tx out.Tx, client *entity.OAuthClient) error {
	err := r.repo.Update(ctx, tx, client)
	if err != nil {
		return err
	}

	// Invalidate cache entries for this client
	if err := r.invalidateCache(ctx, client); err != nil {
		return err
	}

	return nil
}

// Delete deletes an OAuth client and invalidates cache
func (r *CachedOAuthClientRepository) Delete(ctx context.Context, tx out.Tx, client *entity.OAuthClient) error {
	err := r.repo.Delete(ctx, tx, client)
	if err != nil {
		return err
	}

	// Invalidate cache entries for this client
	r.invalidateCache(ctx, client)

	return nil
}

// cacheClient caches an OAuth client with multiple keys
func (r *CachedOAuthClientRepository) cacheClient(ctx context.Context, client *entity.OAuthClient) error {
	if client == nil {
		return nil
	}

	cachedClient := toCachedOAuthClient(client)
	data, err := json.Marshal(cachedClient)
	if err != nil {
		return fmt.Errorf("failed to marshal client for caching: %w", err)
	}

	// Cache by ID
	idKey := fmt.Sprintf("id:%d", client.ID().Value())
	if err := r.cache.Set(ctx, idKey, data); err != nil {
		return fmt.Errorf("failed to cache client by ID: %w", err)
	}

	// Cache by ClientAppID and Provider
	appKey := fmt.Sprintf("app:%s:provider:%s", client.SSAMClientID(), string(client.Provider()))
	if err := r.cache.Set(ctx, appKey, data); err != nil {
		return fmt.Errorf("failed to cache client by AppID and Provider: %w", err)
	}

	return nil
}

// invalidateCache invalidates cache entries for an OAuth client
func (r *CachedOAuthClientRepository) invalidateCache(ctx context.Context, client *entity.OAuthClient) error {
	if client == nil {
		return nil
	}

	// Delete cache by ID
	idKey := fmt.Sprintf("id:%d", client.ID().Value())
	if err := r.cache.Del(ctx, idKey); err != nil {
		return fmt.Errorf("failed to invalidate cache for key %s: %w", idKey, err)
	}

	// Delete cache by ClientAppID and Provider
	appKey := fmt.Sprintf("app:%s:provider:%s", client.SSAMClientID(), string(client.Provider()))
	if err := r.cache.Del(ctx, appKey); err != nil {
		return fmt.Errorf("failed to invalidate cache for key %s: %w", appKey, err)
	}
	return nil
}
