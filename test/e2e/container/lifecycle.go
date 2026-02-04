package container

import (
	"context"
	"fmt"
	"sync"

	"github.com/testcontainers/testcontainers-go"
)

// Lifecycle manages test containers lifecycle
type Lifecycle struct {
	postgres *PostgresContainer
	redis    *RedisContainer
	ctx      context.Context

	mu      sync.Mutex
	started bool
}

// NewLifecycle creates a new container lifecycle manager
func NewLifecycle() *Lifecycle {
	ctx := context.Background()
	return &Lifecycle{
		ctx: ctx,
	}
}

// Start starts all containers
func (l *Lifecycle) Start() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.started {
		return nil
	}

	// Start PostgreSQL container
	postgres, err := StartPostgresContainer(l.ctx)
	if err != nil {
		return fmt.Errorf("failed to start postgres container: %w", err)
	}
	l.postgres = postgres

	// Start Redis container
	redis, err := StartRedisContainer(l.ctx)
	if err != nil {
		_ = l.Stop() // Cleanup postgres if redis fails
		return fmt.Errorf("failed to start redis container: %w", err)
	}
	l.redis = redis

	l.started = true
	return nil
}

// Stop stops all containers
func (l *Lifecycle) Stop() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	var errs []error

	if l.postgres != nil {
		if err := testcontainers.TerminateContainer(l.postgres.Container); err != nil {
			errs = append(errs, fmt.Errorf("failed to terminate postgres container: %w", err))
		}
		l.postgres = nil
	}

	if l.redis != nil {
		if err := testcontainers.TerminateContainer(l.redis.Container); err != nil {
			errs = append(errs, fmt.Errorf("failed to terminate redis container: %w", err))
		}
		l.redis = nil
	}

	l.started = false

	if len(errs) > 0 {
		return fmt.Errorf("errors occurred while stopping containers: %v", errs)
	}

	return nil
}

// Postgres returns the PostgreSQL container
func (l *Lifecycle) Postgres() *PostgresContainer {
	return l.postgres
}

// Redis returns the Redis container
func (l *Lifecycle) Redis() *RedisContainer {
	return l.redis
}
