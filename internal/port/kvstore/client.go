package kvstore

import (
	"context"
	"time"
)

// KVStoreClient defines the interface for key-value store operations
// This abstraction allows different implementations (Redis, Memcached, etcd, etc.)
type KVStoreClient interface {
	// Get retrieves a value by key. Returns ErrKeyNotFound if key doesn't exist.
	Get(ctx context.Context, key string) ([]byte, error)

	// Set stores a key-value pair with an expiration time
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error

	// Delete removes a key
	Delete(ctx context.Context, key string) error

	// Scan iterates over keys matching a pattern
	Scan(ctx context.Context, cursor uint64, match string, count int64) ScanCmd

	// Pipeline returns a pipeliner for batch operations
	Pipeline() Pipeliner

	// Ping checks if the store is accessible
	Ping(ctx context.Context) error

	// Close closes the connection to the store
	Close() error
}

// Pipeliner defines batch operations interface
type Pipeliner interface {
	// Get queues a get operation
	Get(ctx context.Context, key string) StringCmd

	// Set queues a set operation
	Set(ctx context.Context, key string, value any, expiration time.Duration) StatusCmd

	// Del queues a delete operation
	Del(ctx context.Context, keys ...string) IntCmd

	// Exec executes all queued operations
	Exec(ctx context.Context) ([]any, error)

	// Close closes the pipeline
	Close() error
}

// StringCmd represents a string result
type StringCmd interface {
	Bytes() ([]byte, error)
	Result() (string, error)
}

// StatusCmd represents a status result
type StatusCmd interface {
	Err() error
}

// IntCmd represents an integer result
type IntCmd interface {
	Result() (int64, error)
}

// ScanCmd represents a scan operation result
type ScanCmd interface {
	// Iterator returns an iterator for scan results
	Iterator() ScanIterator
	Err() error
}

// ScanIterator iterates over scan results
type ScanIterator interface {
	// Next advances the iterator and returns true if there are more results
	Next(ctx context.Context) bool
	// Val returns the current value
	Val() string
	// Err returns any error encountered during iteration
	Err() error
}

// Errors
var (
	ErrKeyNotFound = &KeyNotFoundError{}
)

// KeyNotFoundError is returned when a key is not found
type KeyNotFoundError struct {
	Key string
}

func (e *KeyNotFoundError) Error() string {
	return "key not found"
}
