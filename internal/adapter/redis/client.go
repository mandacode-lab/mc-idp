package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/mandacode-lab/mc-idp/internal/config"
	portkvstore "github.com/mandacode-lab/mc-idp/internal/port/kvstore"
	"github.com/redis/go-redis/v9"
)

// NewClient creates a KVStore client based on the configuration
func NewClient(cfg *config.Redis) (portkvstore.KVStoreClient, error) {
	switch cfg.Mode {
	case config.RedisModeStandalone:
		client, err := newStandaloneClient(cfg)
		if err != nil {
			return nil, err
		}
		return &RedisKVStoreClient{client: client}, nil

	case config.RedisModeSentinel:
		client, err := newSentinelClient(cfg)
		if err != nil {
			return nil, err
		}
		return &RedisKVStoreClient{client: client}, nil

	case config.RedisModeCluster:
		client, err := newClusterClient(cfg)
		if err != nil {
			return nil, err
		}
		return &RedisKVStoreClient{client: client}, nil

	default:
		return nil, fmt.Errorf("unsupported redis mode: %s", cfg.Mode)
	}
}

// newStandaloneClient creates a new standalone Redis client
func newStandaloneClient(cfg *config.Redis) (*redis.Client, error) {
	if len(cfg.Addrs) == 0 {
		return nil, fmt.Errorf("addrs is required")
	}
	addr := cfg.Addrs[0]

	return redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	}), nil
}

// newSentinelClient creates a new Redis Sentinel client
func newSentinelClient(cfg *config.Redis) (*redis.Client, error) {
	if cfg.MasterName == "" {
		return nil, fmt.Errorf("master_name is required for sentinel mode")
	}
	if len(cfg.Addrs) == 0 {
		return nil, fmt.Errorf("addrs is required for sentinel mode")
	}

	return redis.NewFailoverClient(&redis.FailoverOptions{
		MasterName:    cfg.MasterName,
		SentinelAddrs: cfg.Addrs,
		Password:      cfg.Password,
		DB:            cfg.DB,
	}), nil
}

// newClusterClient creates a new Redis Cluster client
func newClusterClient(cfg *config.Redis) (*redis.ClusterClient, error) {
	if len(cfg.Addrs) == 0 {
		return nil, fmt.Errorf("addrs is required for cluster mode")
	}

	return redis.NewClusterClient(&redis.ClusterOptions{
		Addrs:    cfg.Addrs,
		Password: cfg.Password,
	}), nil
}

// RedisKVStoreClient implements KVStoreClient interface using Redis
type RedisKVStoreClient struct {
	client redis.UniversalClient // *redis.Client or *redis.ClusterClient
}

// Get retrieves a value by key
func (c *RedisKVStoreClient) Get(ctx context.Context, key string) ([]byte, error) {
	data, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil, portkvstore.ErrKeyNotFound
		}
		return nil, err
	}
	return data, nil
}

// Set stores a key-value pair with an expiration time
func (c *RedisKVStoreClient) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	return c.client.Set(ctx, key, value, ttl).Err()
}

// Delete removes a key
func (c *RedisKVStoreClient) Delete(ctx context.Context, key string) error {
	return c.client.Del(ctx, key).Err()
}

// Scan iterates over keys matching a pattern
func (c *RedisKVStoreClient) Scan(ctx context.Context, cursor uint64, match string, count int64) portkvstore.ScanCmd {
	return &redisScanCmd{cmd: c.client.Scan(ctx, cursor, match, count)}
}

// Pipeline returns a pipeliner for batch operations
func (c *RedisKVStoreClient) Pipeline() portkvstore.Pipeliner {
	return &redisPipeliner{pipeline: c.client.Pipeline()}
}

// Ping checks if the store is accessible
func (c *RedisKVStoreClient) Ping(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

// Close closes the connection to the store
func (c *RedisKVStoreClient) Close() error {
	return c.client.Close()
}

// redisPipeliner implements kvstore.Pipeliner interface
type redisPipeliner struct {
	pipeline redis.Pipeliner
}

func (p *redisPipeliner) Get(ctx context.Context, key string) portkvstore.StringCmd {
	return &redisStringCmd{cmd: p.pipeline.Get(ctx, key)}
}

func (p *redisPipeliner) Set(ctx context.Context, key string, value any, expiration time.Duration) portkvstore.StatusCmd {
	return &redisStatusCmd{cmd: p.pipeline.Set(ctx, key, value, expiration)}
}

func (p *redisPipeliner) Del(ctx context.Context, keys ...string) portkvstore.IntCmd {
	return &redisIntCmd{cmd: p.pipeline.Del(ctx, keys...)}
}

func (p *redisPipeliner) Exec(ctx context.Context) ([]any, error) {
	cmds, err := p.pipeline.Exec(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]any, len(cmds))
	for i, cmd := range cmds {
		result[i] = cmd
	}
	return result, nil
}

func (p *redisPipeliner) Close() error {
	return nil
}

// redisStringCmd wraps redis.StringCmd to implement kvstore.StringCmd
type redisStringCmd struct {
	cmd *redis.StringCmd
}

func (c *redisStringCmd) Bytes() ([]byte, error) {
	return c.cmd.Bytes()
}

func (c *redisStringCmd) Result() (string, error) {
	return c.cmd.Result()
}

// redisStatusCmd wraps redis.StatusCmd to implement kvstore.StatusCmd
type redisStatusCmd struct {
	cmd *redis.StatusCmd
}

func (c *redisStatusCmd) Err() error {
	return c.cmd.Err()
}

// redisIntCmd wraps redis.IntCmd to implement kvstore.IntCmd
type redisIntCmd struct {
	cmd *redis.IntCmd
}

func (c *redisIntCmd) Result() (int64, error) {
	return c.cmd.Result()
}

// redisScanCmd wraps redis.ScanCmd to implement kvstore.ScanCmd
type redisScanCmd struct {
	cmd *redis.ScanCmd
}

func (c *redisScanCmd) Iterator() portkvstore.ScanIterator {
	return &redisScanIterator{iter: c.cmd.Iterator()}
}

func (c *redisScanCmd) Err() error {
	return c.cmd.Err()
}

// redisScanIterator wraps redis.ScanIterator to implement kvstore.ScanIterator
type redisScanIterator struct {
	iter *redis.ScanIterator
}

func (i *redisScanIterator) Next(ctx context.Context) bool {
	return i.iter.Next(ctx)
}

func (i *redisScanIterator) Val() string {
	return i.iter.Val()
}

func (i *redisScanIterator) Err() error {
	return i.iter.Err()
}
