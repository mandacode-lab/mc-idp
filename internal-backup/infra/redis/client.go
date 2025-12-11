package redis

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

// Config holds Redis configuration options
type Config struct {
	Addr             string // Redis server address (e.g., "localhost:6379")
	Password         string // Redis password
	DB               int    // Redis database number
	Mode             string // Redis mode: "standalone", "sentinel", "cluster"
	SentinelMaster   string // Master name for sentinel mode
	SentinelPassword string // Password for sentinel
}

// NewClient creates a new Redis universal client based on configuration
func NewClient(ctx context.Context, cfg Config) (redis.UniversalClient, error) {
	var client redis.UniversalClient

	switch cfg.Mode {
	case "standalone", "":
		// Default to standalone mode
		client = redis.NewClient(&redis.Options{
			Addr:     cfg.Addr,
			Password: cfg.Password,
			DB:       cfg.DB,
		})

	case "sentinel":
		if cfg.SentinelMaster == "" {
			return nil, fmt.Errorf("sentinel master name is required for sentinel mode")
		}
		client = redis.NewFailoverClient(&redis.FailoverOptions{
			MasterName:       cfg.SentinelMaster,
			SentinelAddrs:    []string{cfg.Addr},
			Password:         cfg.Password,
			SentinelPassword: cfg.SentinelPassword,
			DB:               cfg.DB,
		})

	case "cluster":
		client = redis.NewClusterClient(&redis.ClusterOptions{
			Addrs:    []string{cfg.Addr},
			Password: cfg.Password,
		})

	default:
		return nil, fmt.Errorf("unsupported redis mode: %s", cfg.Mode)
	}

	// Test connection
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	return client, nil
}

// NewClientFromURL creates a Redis client from a connection URL
func NewClientFromURL(ctx context.Context, url string) (redis.UniversalClient, error) {
	opt, err := redis.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("failed to parse redis URL: %w", err)
	}

	client := redis.NewClient(opt)

	// Test connection
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	return client, nil
}
