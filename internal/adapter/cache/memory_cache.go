package cache

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

// cacheItem represents an item stored in cache with expiration
type cacheItem struct {
	data      []byte
	expiresAt time.Time
}

// isExpired checks if the cache item has expired
func (item *cacheItem) isExpired() bool {
	return time.Now().After(item.expiresAt)
}

// MemoryCache provides an in-memory cache implementation
type MemoryCache struct {
	store  sync.Map
	config out.CacheConfig
	mutex  sync.RWMutex
	done   chan struct{} // channel to signal cleanup goroutine to stop
}

// NewMemoryCache creates a new memory cache with the given configuration
func NewMemoryCache(config out.CacheConfig) out.CacheStore {
	if config.DefaultExpiration <= 0 {
		config.DefaultExpiration = 5 * time.Minute // default 5 minutes
	}

	cache := &MemoryCache{
		config: config,
		done:   make(chan struct{}),
	}

	// Start cleanup goroutine
	go cache.cleanupLoop()

	return cache
}

// Get retrieves a value by key
func (c *MemoryCache) Get(ctx context.Context, key string) ([]byte, error) {
	if key == "" {
		return nil, errors.New("key cannot be empty")
	}

	fullKey := c.config.KeyPrefix + key
	value, ok := c.store.Load(fullKey)
	if !ok {
		return nil, nil // cache miss
	}

	item, ok := value.(*cacheItem)
	if !ok {
		c.store.Delete(fullKey) // remove corrupted item
		return nil, nil
	}

	if item.isExpired() {
		c.store.Delete(fullKey)
		return nil, nil // expired
	}

	return item.data, nil
}

// Set stores a value with key using configured expiration
func (c *MemoryCache) Set(ctx context.Context, key string, value []byte) error {
	if key == "" {
		return errors.New("key cannot be empty")
	}

	if value == nil {
		return errors.New("value cannot be nil")
	}

	fullKey := c.config.KeyPrefix + key
	item := &cacheItem{
		data:      make([]byte, len(value)),
		expiresAt: time.Now().Add(c.config.DefaultExpiration),
	}
	copy(item.data, value)

	c.store.Store(fullKey, item)
	return nil
}

// Del deletes a key
func (c *MemoryCache) Del(ctx context.Context, key string) error {
	if key == "" {
		return errors.New("key cannot be empty")
	}

	fullKey := c.config.KeyPrefix + key
	c.store.Delete(fullKey)
	return nil
}

// Exists checks if a key exists and is not expired
func (c *MemoryCache) Exists(ctx context.Context, key string) (bool, error) {
	if key == "" {
		return false, errors.New("key cannot be empty")
	}

	fullKey := c.config.KeyPrefix + key
	value, ok := c.store.Load(fullKey)
	if !ok {
		return false, nil
	}

	item, ok := value.(*cacheItem)
	if !ok {
		c.store.Delete(fullKey) // remove corrupted item
		return false, nil
	}

	if item.isExpired() {
		c.store.Delete(fullKey)
		return false, nil
	}

	return true, nil
}

// Close stops the cleanup goroutine
func (c *MemoryCache) Close() error {
	close(c.done)
	return nil
}

// cleanupLoop runs in a goroutine to periodically remove expired items
func (c *MemoryCache) cleanupLoop() {
	ticker := time.NewTicker(c.config.DefaultExpiration / 2) // cleanup every half of expiration time
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.cleanup()
		case <-c.done:
			return
		}
	}
}

// cleanup removes expired items from the cache
func (c *MemoryCache) cleanup() {
	now := time.Now()
	keysToDelete := make([]string, 0)

	c.store.Range(func(key, value interface{}) bool {
		keyStr, ok := key.(string)
		if !ok {
			return true
		}

		// Only process keys that match our prefix (if prefix is set)
		if c.config.KeyPrefix != "" && !strings.HasPrefix(keyStr, c.config.KeyPrefix) {
			return true
		}

		item, ok := value.(*cacheItem)
		if !ok {
			keysToDelete = append(keysToDelete, keyStr)
			return true
		}

		if now.After(item.expiresAt) {
			keysToDelete = append(keysToDelete, keyStr)
		}

		return true
	})

	// Delete expired items
	for _, key := range keysToDelete {
		c.store.Delete(key)
	}
}
