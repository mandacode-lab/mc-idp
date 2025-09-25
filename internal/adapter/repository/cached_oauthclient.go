package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/mandacode-com/mandacode-idp/internal/domain/oauthclient"
	oauthclientval "github.com/mandacode-com/mandacode-idp/internal/domain/oauthclient/value"
	sharedval "github.com/mandacode-com/mandacode-idp/internal/domain/shared_val"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

// CachedOAuthClient represents an OAuth client for caching purposes
type CachedOAuthClient struct {
	ID               int64     `json:"id"`
	ClientAppID      string    `json:"client_app_id"`
	Provider         string    `json:"provider"`
	OAuthClientID    string    `json:"oauth_client_id"`
	OAuthSecretCt    []byte    `json:"oauth_secret_ct"`
	OAuthSecretNonce []byte    `json:"oauth_secret_nonce"`
	DekWrapped       []byte    `json:"dek_wrapped"`
	DekNonce         []byte    `json:"dek_nonce"`
	DekRotatedAt     time.Time `json:"dek_rotated_at"`
	RedirectURI      string    `json:"redirect_uri"`
	Scopes           []string  `json:"scopes"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// toCachedOAuthClient converts a domain OAuth client to a cached representation
func toCachedOAuthClient(client *oauthclient.OAuthClient) *CachedOAuthClient {
	if client == nil {
		return nil
	}

	return &CachedOAuthClient{
		ID:               client.ID().Value(),
		ClientAppID:      client.ClientAppID().Value().String(),
		Provider:         string(client.Provider()),
		OAuthClientID:    client.OAuthClientID().String(),
		OAuthSecretCt:    client.OAuthSecretCt(),
		OAuthSecretNonce: client.OAuthSecretNonce(),
		DekWrapped:       client.DekWrapped(),
		DekNonce:         client.DekNonce(),
		DekRotatedAt:     client.DekRotatedAt(),
		RedirectURI:      client.RedirectURI(),
		Scopes:           client.Scopes(),
		CreatedAt:        client.CreatedAt(),
		UpdatedAt:        client.UpdatedAt(),
	}
}

// toDomainOAuthClient converts a cached representation back to a domain OAuth client
func (c *CachedOAuthClient) toDomainOAuthClient() (*oauthclient.OAuthClient, error) {
	if c == nil {
		return nil, nil
	}

	// Parse UUID
	clientAppUUID, err := uuid.Parse(c.ClientAppID)
	if err != nil {
		return nil, fmt.Errorf("parsing client app ID: %w", err)
	}

	return oauthclient.NewOAuthClient(
		oauthclientval.NewID(c.ID),
		sharedval.NewClientAppID(clientAppUUID),
		sharedval.Provider(c.Provider),
		oauthclientval.NewOAuthClientID(c.OAuthClientID),
		c.OAuthSecretCt,
		c.OAuthSecretNonce,
		c.DekWrapped,
		c.DekNonce,
		c.DekRotatedAt,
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
func (r *CachedOAuthClientQueryRepository) FindByID(ctx context.Context, id oauthclientval.ID) (*oauthclient.OAuthClient, error) {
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
func (r *CachedOAuthClientQueryRepository) FindByClientAppIDAndProvider(ctx context.Context, clientAppID sharedval.ClientAppID, provider sharedval.Provider) (*oauthclient.OAuthClient, error) {
	cacheKey := fmt.Sprintf("app:%s:provider:%s", clientAppID.Value().String(), string(provider))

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
func (r *CachedOAuthClientQueryRepository) List(ctx context.Context, filter *out.OAuthClientListFilter, options *out.OAuthClientListOptions) ([]*oauthclient.OAuthClient, int, error) {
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
func (r *CachedOAuthClientRepository) Create(ctx context.Context, tx out.Tx, client *oauthclient.OAuthClient) (*oauthclient.OAuthClient, error) {
	created, err := r.repo.Create(ctx, tx, client)
	if err != nil {
		return nil, err
	}

	// Cache the created client
	if created != nil {
		r.cacheClient(ctx, created)
	}

	return created, nil
}

// Update updates an OAuth client and invalidates cache
func (r *CachedOAuthClientRepository) Update(ctx context.Context, tx out.Tx, client *oauthclient.OAuthClient) error {
	err := r.repo.Update(ctx, tx, client)
	if err != nil {
		return err
	}

	// Invalidate cache entries for this client
	r.invalidateCache(ctx, client)

	return nil
}

// Delete deletes an OAuth client and invalidates cache
func (r *CachedOAuthClientRepository) Delete(ctx context.Context, tx out.Tx, client *oauthclient.OAuthClient) error {
	err := r.repo.Delete(ctx, tx, client)
	if err != nil {
		return err
	}

	// Invalidate cache entries for this client
	r.invalidateCache(ctx, client)

	return nil
}

// cacheClient caches an OAuth client with multiple keys
func (r *CachedOAuthClientRepository) cacheClient(ctx context.Context, client *oauthclient.OAuthClient) {
	if client == nil {
		return
	}

	cachedClient := toCachedOAuthClient(client)
	data, err := json.Marshal(cachedClient)
	if err != nil {
		return
	}

	// Cache by ID
	idKey := fmt.Sprintf("id:%d", client.ID().Value())
	r.cache.Set(ctx, idKey, data)

	// Cache by ClientAppID and Provider
	appKey := fmt.Sprintf("app:%s:provider:%s", client.ClientAppID().Value().String(), string(client.Provider()))
	r.cache.Set(ctx, appKey, data)
}

// invalidateCache invalidates cache entries for an OAuth client
func (r *CachedOAuthClientRepository) invalidateCache(ctx context.Context, client *oauthclient.OAuthClient) {
	if client == nil {
		return
	}

	// Delete cache by ID
	idKey := fmt.Sprintf("id:%d", client.ID().Value())
	r.cache.Del(ctx, idKey)

	// Delete cache by ClientAppID and Provider
	appKey := fmt.Sprintf("app:%s:provider:%s", client.ClientAppID().Value().String(), string(client.Provider()))
	r.cache.Del(ctx, appKey)
}
