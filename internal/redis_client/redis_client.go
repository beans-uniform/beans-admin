package redis_client

import (
	"context"
	"time"

	"beans/admin/internal/config"

	"github.com/redis/go-redis/v9"
)

type CompatibleRedisClient interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	Exists(ctx context.Context, keys ...string) (int64, error)
	Expire(ctx context.Context, key string, expiration time.Duration) (bool, error)
	Incr(ctx context.Context, key string) (int64, error)
	Decr(ctx context.Context, key string) (int64, error)
	HSet(ctx context.Context, key string, values ...interface{}) (int64, error)
	HGet(ctx context.Context, key, field string) (string, error)
	HGetAll(ctx context.Context, key string) (map[string]string, error)
	LPush(ctx context.Context, key string, values ...interface{}) (int64, error)
	RPop(ctx context.Context, key string) (string, error)
	Pipeline(ctx context.Context) (redis.Pipeliner, error)

	Eval(ctx context.Context, script string, keys []string, args ...interface{}) *redis.Cmd
	EvalSha(ctx context.Context, sha1 string, keys []string, args ...interface{}) *redis.Cmd
	ScriptExists(ctx context.Context, hashes ...string) *redis.BoolSliceCmd
	ScriptLoad(ctx context.Context, script string) *redis.StringCmd
	Del(ctx context.Context, keys ...string) *redis.IntCmd

	EvalRO(ctx context.Context, script string, keys []string, args ...interface{}) *redis.Cmd
	EvalShaRO(ctx context.Context, sha1 string, keys []string, args ...interface{}) *redis.Cmd

	IsHealthy() bool
	GetConnectionState() ConnectionState
	GetLastError() error
	GetStats() map[string]interface{}
	Close() error
}

// ClientOptions for creating Redis client
type ClientOptions struct {
	MaxRetries          int
	RetryInterval       time.Duration
	HealthCheckInterval time.Duration
	OnConnect           func()
	OnDisconnect        func(error)
	OnError             func(error)
}

// DefaultClientOptions returns default options
func DefaultClientOptions() *ClientOptions {
	return &ClientOptions{
		MaxRetries:          3,
		RetryInterval:       time.Second * 2,
		HealthCheckInterval: time.Second * 30,
	}
}

func NewOwnerRedisClient(cfg *config.RedisConfig, opts *ClientOptions) (CompatibleRedisClient, error) {
	if cfg.IsCluster {
		return NewRedisClusterClient(cfg, opts)
	}
	return NewRedisSingleClient(cfg, opts)
}
