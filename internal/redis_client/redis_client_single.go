package redis_client

import (
	"context"
	"fmt"
	"sync"
	"time"

	"beans/admin/internal/config"
	"beans/admin/internal/logger"

	"github.com/redis/go-redis/v9"
)

// RedisClient wraps redis.Client with additional functionality
type RedisClient struct {
	client    *redis.Client
	config    *config.RedisConfig
	mu        sync.RWMutex
	isHealthy bool
	stopCh    chan struct{}
	wg        sync.WaitGroup
	ctx       context.Context
	cancel    context.CancelFunc

	// Connection state
	connState   ConnectionState
	lastError   error
	lastConnect time.Time

	// Retry configuration
	maxRetries          int
	retryInterval       time.Duration
	healthCheckInterval time.Duration

	// Callbacks
	onConnect    func()
	onDisconnect func(error)
	onError      func(error)
}

// ConnectionState represents the connection state
type ConnectionState int

const (
	StateDisconnected ConnectionState = iota
	StateConnecting
	StateConnected
	StateReconnecting
)

// String returns the string representation of ConnectionState
func (s ConnectionState) String() string {
	switch s {
	case StateDisconnected:
		return "disconnected"
	case StateConnecting:
		return "connecting"
	case StateConnected:
		return "connected"
	case StateReconnecting:
		return "reconnecting"
	default:
		return "unknown"
	}
}

// NewRedisSingleClient creates a new Redis single client with reconnection capability
func NewRedisSingleClient(cfg *config.RedisConfig, opts *ClientOptions) (*RedisClient, error) {
	if opts == nil {
		opts = DefaultClientOptions()
	}

	ctx, cancel := context.WithCancel(context.Background())

	rc := &RedisClient{
		config:              cfg,
		ctx:                 ctx,
		cancel:              cancel,
		stopCh:              make(chan struct{}),
		maxRetries:          opts.MaxRetries,
		retryInterval:       opts.RetryInterval,
		healthCheckInterval: opts.HealthCheckInterval,
		onConnect:           opts.OnConnect,
		onDisconnect:        opts.OnDisconnect,
		onError:             opts.OnError,
		connState:           StateDisconnected,
	}

	// Initial connection
	if err := rc.connect(); err != nil {
		return nil, fmt.Errorf("initial connection failed: %w", err)
	}

	// Start health check and reconnection goroutine
	rc.wg.Add(1)
	go rc.healthCheckLoop()

	return rc, nil
}

// connect establishes connection to Redis
func (rc *RedisClient) connect() error {
	rc.mu.Lock()
	defer rc.mu.Unlock()

	log := logger.FromContext(rc.ctx)

	rc.connState = StateConnecting

	// Create Redis client options
	opts := &redis.Options{
		Addr:       rc.config.Addr,
		DB:         rc.config.DB,
		MaxRetries: rc.maxRetries,
		// RetryDelayFunc: func(retry int, err error) time.Duration {
		// 	return rc.retryInterval
		// },
		DialTimeout:     time.Second * 5,
		ReadTimeout:     time.Second * 3,
		WriteTimeout:    time.Second * 3,
		PoolSize:        10,
		MinIdleConns:    5,
		MaxIdleConns:    10,
		ConnMaxLifetime: time.Hour,
		ConnMaxIdleTime: time.Minute * 30,

		// Connection hooks
		OnConnect: func(ctx context.Context, cn *redis.Conn) error {
			log.Info("Redis connection established")
			return nil
		},
	}

	if rc.config.UserName != "" {
		opts.Username = rc.config.UserName
	}
	if rc.config.Password != "" {
		opts.Password = rc.config.Password
	}

	// Create new client
	rc.client = redis.NewClient(opts)

	// Test connection
	ctx, cancel := context.WithTimeout(rc.ctx, time.Second*5)
	defer cancel()

	if err := rc.client.Ping(ctx).Err(); err != nil {
		rc.connState = StateDisconnected
		rc.lastError = err
		log.Errorf("Redis connection test failed: %v", err)
		return fmt.Errorf("redis ping failed: %w", err)
	}

	rc.connState = StateConnected
	rc.isHealthy = true
	rc.lastConnect = time.Now()
	rc.lastError = nil

	log.Infof("Redis connected successfully to %s", rc.config.Addr)

	if rc.onConnect != nil {
		rc.onConnect()
	}

	return nil
}

// reconnect attempts to reconnect to Redis
func (rc *RedisClient) reconnect() {
	rc.mu.Lock()
	if rc.connState == StateReconnecting {
		rc.mu.Unlock()
		return // Already reconnecting
	}
	rc.connState = StateReconnecting
	rc.mu.Unlock()

	log := logger.FromContext(rc.ctx)
	log.Warn("Starting Redis reconnection...")

	// Close existing connection
	if rc.client != nil {
		rc.client.Close()
	}

	// Retry connection with exponential backoff
	for attempt := 1; attempt <= rc.maxRetries; attempt++ {
		select {
		case <-rc.ctx.Done():
			return
		default:
		}

		log.Infof("Redis reconnection attempt %d/%d", attempt, rc.maxRetries)

		if err := rc.connect(); err == nil {
			log.Info("Redis reconnected successfully")
			return
		}

		if attempt < rc.maxRetries {
			backoff := time.Duration(attempt) * rc.retryInterval
			log.Warnf("Redis reconnection failed, retrying in %v", backoff)

			select {
			case <-time.After(backoff):
			case <-rc.ctx.Done():
				return
			}
		}
	}

	rc.mu.Lock()
	rc.connState = StateDisconnected
	rc.isHealthy = false
	rc.mu.Unlock()

	log.Error("Redis reconnection failed after all attempts")

	if rc.onDisconnect != nil {
		rc.onDisconnect(rc.lastError)
	}
}

// healthCheckLoop monitors Redis connection health
func (rc *RedisClient) healthCheckLoop() {
	defer rc.wg.Done()

	// log := logger.FromContext(rc.ctx)
	ticker := time.NewTicker(rc.healthCheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-rc.ctx.Done():
			return
		case <-rc.stopCh:
			return
		case <-ticker.C:
			rc.checkHealth()
		}
	}
}

// checkHealth performs health check
func (rc *RedisClient) checkHealth() {
	rc.mu.RLock()
	client := rc.client
	rc.mu.RUnlock()

	if client == nil {
		rc.triggerReconnect(fmt.Errorf("redis client is nil"))
		return
	}

	ctx, cancel := context.WithTimeout(rc.ctx, time.Second*3)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		rc.triggerReconnect(err)
		return
	}

	rc.mu.Lock()
	rc.isHealthy = true
	rc.lastError = nil
	rc.mu.Unlock()
}

// triggerReconnect triggers reconnection
func (rc *RedisClient) triggerReconnect(err error) {
	rc.mu.Lock()
	rc.isHealthy = false
	rc.lastError = err
	rc.mu.Unlock()

	log := logger.FromContext(rc.ctx)
	log.Errorf("Redis health check failed: %v", err)

	if rc.onError != nil {
		rc.onError(err)
	}

	go rc.reconnect()
}

// executeWithRetry executes a Redis command with retry logic
func (rc *RedisClient) executeWithRetry(ctx context.Context, cmd func(*redis.Client) error) error {
	var lastErr error

	for attempt := 0; attempt <= rc.maxRetries; attempt++ {
		rc.mu.RLock()
		client := rc.client
		isHealthy := rc.isHealthy
		rc.mu.RUnlock()

		if client == nil || !isHealthy {
			if attempt == 0 {
				// Trigger immediate reconnection on first attempt
				go rc.reconnect()
			}

			// Wait for potential reconnection
			select {
			case <-time.After(rc.retryInterval):
			case <-ctx.Done():
				return ctx.Err()
			}
			continue
		}

		if err := cmd(client); err != nil {
			lastErr = err

			// Check if it's a connection error
			if isConnectionError(err) {
				rc.triggerReconnect(err)

				// Wait before retry
				select {
				case <-time.After(rc.retryInterval):
				case <-ctx.Done():
					return ctx.Err()
				}
				continue
			}

			// Non-connection error, return immediately
			return err
		}

		return nil
	}

	return fmt.Errorf("redis operation failed after %d attempts, last error: %w", rc.maxRetries, lastErr)
}

// isConnectionError checks if error is connection-related
func isConnectionError(err error) bool {
	if err == nil {
		return false
	}

	// Check for common connection errors
	errStr := err.Error()
	return err == redis.Nil ||
		err == context.DeadlineExceeded ||
		err == context.Canceled ||
		contains(errStr, "connection refused") ||
		contains(errStr, "connection reset") ||
		contains(errStr, "broken pipe") ||
		contains(errStr, "no such host") ||
		contains(errStr, "network is unreachable") ||
		contains(errStr, "i/o timeout")
}

// contains checks if string contains substring (case-insensitive)
func contains(str, substr string) bool {
	return len(str) >= len(substr) &&
		str[:len(substr)] == substr ||
		(len(str) > len(substr) && contains(str[1:], substr))
}

// Basic Redis operations with retry logic

// Set sets a key-value pair
func (rc *RedisClient) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return rc.executeWithRetry(ctx, func(client *redis.Client) error {
		return client.Set(ctx, key, value, expiration).Err()
	})
}

// Get gets a value by key
func (rc *RedisClient) Get(ctx context.Context, key string) (string, error) {
	var result string
	err := rc.executeWithRetry(ctx, func(client *redis.Client) error {
		val, err := client.Get(ctx, key).Result()
		if err != nil {
			return err
		}
		result = val
		return nil
	})
	return result, err
}

// Del deletes keys
// func (rc *RedisClient) Del(ctx context.Context, keys ...string) (int64, error) {
// 	var result int64
// 	err := rc.executeWithRetry(ctx, func(client *redis.Client) error {
// 		val, err := client.Del(ctx, keys...).Result()
// 		if err != nil {
// 			return err
// 		}
// 		result = val
// 		return nil
// 	})
// 	return result, err
// }

// Del deletes keys
func (rc *RedisClient) Del(ctx context.Context, keys ...string) *redis.IntCmd {
	return rc.client.Del(ctx, keys...)
}

// Exists checks if keys exist
func (rc *RedisClient) Exists(ctx context.Context, keys ...string) (int64, error) {
	var result int64
	err := rc.executeWithRetry(ctx, func(client *redis.Client) error {
		val, err := client.Exists(ctx, keys...).Result()
		if err != nil {
			return err
		}
		result = val
		return nil
	})
	return result, err
}

// Expire sets expiration for a key
func (rc *RedisClient) Expire(ctx context.Context, key string, expiration time.Duration) (bool, error) {
	var result bool
	err := rc.executeWithRetry(ctx, func(client *redis.Client) error {
		val, err := client.Expire(ctx, key, expiration).Result()
		if err != nil {
			return err
		}
		result = val
		return nil
	})
	return result, err
}

// Incr increments a key
func (rc *RedisClient) Incr(ctx context.Context, key string) (int64, error) {
	var result int64
	err := rc.executeWithRetry(ctx, func(client *redis.Client) error {
		val, err := client.Incr(ctx, key).Result()
		if err != nil {
			return err
		}
		result = val
		return nil
	})
	return result, err
}

// Decr decrements a key
func (rc *RedisClient) Decr(ctx context.Context, key string) (int64, error) {
	var result int64
	err := rc.executeWithRetry(ctx, func(client *redis.Client) error {
		val, err := client.Decr(ctx, key).Result()
		if err != nil {
			return err
		}
		result = val
		return nil
	})
	return result, err
}

// HSet sets hash field
func (rc *RedisClient) HSet(ctx context.Context, key string, values ...interface{}) (int64, error) {
	var result int64
	err := rc.executeWithRetry(ctx, func(client *redis.Client) error {
		val, err := client.HSet(ctx, key, values...).Result()
		if err != nil {
			return err
		}
		result = val
		return nil
	})
	return result, err
}

// HGet gets hash field
func (rc *RedisClient) HGet(ctx context.Context, key, field string) (string, error) {
	var result string
	err := rc.executeWithRetry(ctx, func(client *redis.Client) error {
		val, err := client.HGet(ctx, key, field).Result()
		if err != nil {
			return err
		}
		result = val
		return nil
	})
	return result, err
}

// HGetAll gets all hash fields
func (rc *RedisClient) HGetAll(ctx context.Context, key string) (map[string]string, error) {
	var result map[string]string
	err := rc.executeWithRetry(ctx, func(client *redis.Client) error {
		val, err := client.HGetAll(ctx, key).Result()
		if err != nil {
			return err
		}
		result = val
		return nil
	})
	return result, err
}

// LPush pushes to list
func (rc *RedisClient) LPush(ctx context.Context, key string, values ...interface{}) (int64, error) {
	var result int64
	err := rc.executeWithRetry(ctx, func(client *redis.Client) error {
		val, err := client.LPush(ctx, key, values...).Result()
		if err != nil {
			return err
		}
		result = val
		return nil
	})
	return result, err
}

// RPop pops from list
func (rc *RedisClient) RPop(ctx context.Context, key string) (string, error) {
	var result string
	err := rc.executeWithRetry(ctx, func(client *redis.Client) error {
		val, err := client.RPop(ctx, key).Result()
		if err != nil {
			return err
		}
		result = val
		return nil
	})
	return result, err
}

// Eval executes Lua script
// func (rc *RedisClient) Eval(ctx context.Context, script string, keys []string, args ...interface{}) (interface{}, error) {
// 	var result interface{}
// 	err := rc.executeWithRetry(ctx, func(client *redis.Client) error {
// 		val, err := client.Eval(ctx, script, keys, args...).Result()
// 		if err != nil {
// 			return err
// 		}
// 		result = val
// 		return nil
// 	})
// 	return result, err
// }

// Eval executes Lua script
func (rc *RedisClient) Eval(ctx context.Context, script string, keys []string, args ...interface{}) *redis.Cmd {
	return rc.client.Eval(ctx, script, keys, args...)
}

// EvalSha executes Lua script
func (rc *RedisClient) EvalSha(ctx context.Context, sha1 string, keys []string, args ...interface{}) *redis.Cmd {
	return rc.client.EvalSha(ctx, sha1, keys, args...)
}

// EvalRO executes Lua script read-only
// func (rc *RedisClient) EvalRO(ctx context.Context, script string, keys []string, args ...interface{}) (interface{}, error) {
// 	var result interface{}
// 	err := rc.executeWithRetry(ctx, func(client *redis.Client) error {
// 		val, err := client.EvalRO(ctx, script, keys, args...).Result()
// 		if err != nil {
// 			return err
// 		}
// 		result = val
// 		return nil
// 	})
// 	return result, err
// }

// EvalRO executes Lua script read-only
func (rc *RedisClient) EvalRO(ctx context.Context, script string, keys []string, args ...interface{}) *redis.Cmd {
	return rc.client.EvalRO(ctx, script, keys, args...)
}

// EvalShaRO executes Lua script read-only
// func (rc *RedisClient) EvalShaRO(ctx context.Context, sha1 string, keys []string, args ...interface{}) (interface{}, error) {
// 	var result interface{}
// 	err := rc.executeWithRetry(ctx, func(client *redis.Client) error {
// 		val, err := client.EvalShaRO(ctx, sha1, keys, args...).Result()
// 		if err != nil {
// 			return err
// 		}
// 		result = val
// 		return nil
// 	})
// 	return result, err
// }

// EvalShaRO executes Lua script read-only
func (rc *RedisClient) EvalShaRO(ctx context.Context, sha1 string, keys []string, args ...interface{}) *redis.Cmd {
	return rc.client.EvalShaRO(ctx, sha1, keys, args...)
}

// ScriptLoad loads a Lua script
func (rc *RedisClient) ScriptLoad(ctx context.Context, script string) *redis.StringCmd {
	return rc.client.ScriptLoad(ctx, script)
}

// ScriptExists checks if scripts exist
func (rc *RedisClient) ScriptExists(ctx context.Context, hashes ...string) *redis.BoolSliceCmd {
	return rc.client.ScriptExists(ctx, hashes...)
}

// Pipeline returns a pipeline for batch operations
func (rc *RedisClient) Pipeline(ctx context.Context) (redis.Pipeliner, error) {
	rc.mu.RLock()
	client := rc.client
	isHealthy := rc.isHealthy
	rc.mu.RUnlock()

	if client == nil || !isHealthy {
		return nil, fmt.Errorf("redis client is not available")
	}

	return client.Pipeline(), nil
}

// GetClient returns the underlying Redis client (use with caution)
func (rc *RedisClient) GetClient() *redis.Client {
	rc.mu.RLock()
	defer rc.mu.RUnlock()
	return rc.client
}

// IsHealthy returns the health status
func (rc *RedisClient) IsHealthy() bool {
	rc.mu.RLock()
	defer rc.mu.RUnlock()
	return rc.isHealthy
}

// GetConnectionState returns the connection state
func (rc *RedisClient) GetConnectionState() ConnectionState {
	rc.mu.RLock()
	defer rc.mu.RUnlock()
	return rc.connState
}

// GetLastError returns the last error
func (rc *RedisClient) GetLastError() error {
	rc.mu.RLock()
	defer rc.mu.RUnlock()
	return rc.lastError
}

// GetStats returns connection statistics
func (rc *RedisClient) GetStats() map[string]interface{} {
	rc.mu.RLock()
	defer rc.mu.RUnlock()

	stats := map[string]interface{}{
		"is_healthy":       rc.isHealthy,
		"connection_state": rc.connState.String(),
		"last_connect":     rc.lastConnect,
		"redis_addr":       rc.config.Addr,
		"redis_db":         rc.config.DB,
	}

	if rc.lastError != nil {
		stats["last_error"] = rc.lastError.Error()
	}

	if rc.client != nil {
		poolStats := rc.client.PoolStats()
		stats["pool_hits"] = poolStats.Hits
		stats["pool_misses"] = poolStats.Misses
		stats["pool_timeouts"] = poolStats.Timeouts
		stats["pool_total_conns"] = poolStats.TotalConns
		stats["pool_idle_conns"] = poolStats.IdleConns
		stats["pool_stale_conns"] = poolStats.StaleConns
	}

	return stats
}

// Close closes the Redis client
func (rc *RedisClient) Close() error {
	log := logger.FromContext(rc.ctx)
	log.Info("Closing Redis client...")

	// Cancel context to stop background goroutines
	rc.cancel()

	// Signal health check to stop
	close(rc.stopCh)

	// Wait for goroutines to finish
	rc.wg.Wait()

	// Close Redis client
	rc.mu.Lock()
	defer rc.mu.Unlock()

	if rc.client != nil {
		err := rc.client.Close()
		rc.client = nil
		rc.isHealthy = false
		rc.connState = StateDisconnected

		log.Info("Redis client closed")
		return err
	}

	return nil
}
