package redis

import (
	"context"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/config"
	"github.com/redis/go-redis/v9"
)

// Client wraps a Redis client.
type Client struct {
	*redis.Client
}

// NewClient creates a new Redis client from configuration.
func NewClient(cfg config.Redis) *Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Address(),
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	return &Client{Client: rdb}
}

// Ping checks if the Redis connection is alive.
func (c *Client) Ping(timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return c.Client.Ping(ctx).Err()
}

// Close closes the Redis connection.
func (c *Client) Close() error {
	return c.Client.Close()
}
