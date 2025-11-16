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

// RedisClusterClient wraps redis.ClusterClient with additional functionality
type RedisClusterClient struct {
	client    *redis.ClusterClient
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

// NewRedisClusterClient creates a new Redis cluster client with reconnection capability
func NewRedisClusterClient(cfg *config.RedisConfig, opts *ClientOptions) (*RedisClusterClient, error) {
	if opts == nil {
		opts = DefaultClientOptions()
	}

	if !cfg.IsCluster {
		return nil, fmt.Errorf("configuration is not set for cluster mode")
	}

	if len(cfg.ClusterAddrs) == 0 {
		return nil, fmt.Errorf("cluster addresses cannot be empty")
	}

	ctx, cancel := context.WithCancel(context.Background())

	rcc := &RedisClusterClient{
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
	if err := rcc.connect(); err != nil {
		return nil, fmt.Errorf("initial cluster connection failed: %w", err)
	}

	// Start health check and reconnection goroutine
	rcc.wg.Add(1)
	go rcc.healthCheckLoop()

	return rcc, nil
}

// connect establishes connection to Redis cluster
func (rcc *RedisClusterClient) connect() error {
	rcc.mu.Lock()
	defer rcc.mu.Unlock()

	log := logger.FromContext(rcc.ctx)

	rcc.connState = StateConnecting

	// Create Redis cluster client options
	opts := &redis.ClusterOptions{
		Addrs:        rcc.config.ClusterAddrs,
		MaxRetries:   rcc.maxRetries,
		DialTimeout:  time.Second * 5,
		ReadTimeout:  time.Second * 3,
		WriteTimeout: time.Second * 3,
		PoolSize:     10,
		MinIdleConns: 5,
		// Cluster specific options
		ReadOnly:        false,
		RouteByLatency:  false,
		RouteRandomly:   false,
		MaxRedirects:    3,
		ClusterSlots:    nil,
		ConnMaxLifetime: time.Hour,
		ConnMaxIdleTime: time.Minute * 30,

		// Connection hooks
		OnConnect: func(ctx context.Context, cn *redis.Conn) error {
			log.Info("Redis cluster connection established")
			return nil
		},
	}
	if rcc.config.UserName != "" {
		opts.Username = rcc.config.UserName
	}
	if rcc.config.Password != "" {
		opts.Password = rcc.config.Password
	}

	// Create new cluster client
	rcc.client = redis.NewClusterClient(opts)

	// Test cluster connection
	ctx, cancel := context.WithTimeout(rcc.ctx, time.Second*10)
	defer cancel()

	if err := rcc.client.Ping(ctx).Err(); err != nil {
		rcc.connState = StateDisconnected
		rcc.lastError = err
		log.Errorf("Redis cluster connection test failed: %v", err)
		return fmt.Errorf("redis cluster ping failed: %w", err)
	}

	// Check cluster info
	clusterInfo := rcc.client.ClusterInfo(ctx).Val()
	log.Infof("Redis cluster info: %s", clusterInfo)

	rcc.connState = StateConnected
	rcc.isHealthy = true
	rcc.lastConnect = time.Now()
	rcc.lastError = nil

	log.Infof("Redis cluster connected successfully to nodes: %v", rcc.config.ClusterAddrs)

	if rcc.onConnect != nil {
		rcc.onConnect()
	}

	return nil
}

// reconnect attempts to reconnect to Redis cluster
func (rcc *RedisClusterClient) reconnect() {
	rcc.mu.Lock()
	if rcc.connState == StateReconnecting {
		rcc.mu.Unlock()
		return // Already reconnecting
	}
	rcc.connState = StateReconnecting
	rcc.mu.Unlock()

	log := logger.FromContext(rcc.ctx)
	log.Warn("Starting Redis cluster reconnection...")

	// Close existing connection
	if rcc.client != nil {
		rcc.client.Close()
	}

	// Retry connection with exponential backoff
	for attempt := 1; attempt <= rcc.maxRetries; attempt++ {
		select {
		case <-rcc.ctx.Done():
			return
		default:
		}

		log.Infof("Redis cluster reconnection attempt %d/%d", attempt, rcc.maxRetries)

		if err := rcc.connect(); err == nil {
			log.Info("Redis cluster reconnected successfully")
			return
		}

		if attempt < rcc.maxRetries {
			backoff := time.Duration(attempt) * rcc.retryInterval
			log.Warnf("Redis cluster reconnection failed, retrying in %v", backoff)

			select {
			case <-time.After(backoff):
			case <-rcc.ctx.Done():
				return
			}
		}
	}

	rcc.mu.Lock()
	rcc.connState = StateDisconnected
	rcc.isHealthy = false
	rcc.mu.Unlock()

	log.Error("Redis cluster reconnection failed after all attempts")

	if rcc.onDisconnect != nil {
		rcc.onDisconnect(rcc.lastError)
	}
}

// healthCheckLoop monitors Redis cluster connection health
func (rcc *RedisClusterClient) healthCheckLoop() {
	defer rcc.wg.Done()

	ticker := time.NewTicker(rcc.healthCheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-rcc.ctx.Done():
			return
		case <-rcc.stopCh:
			return
		case <-ticker.C:
			rcc.checkHealth()
		}
	}
}

// checkHealth performs health check on cluster
func (rcc *RedisClusterClient) checkHealth() {
	rcc.mu.RLock()
	client := rcc.client
	rcc.mu.RUnlock()

	if client == nil {
		rcc.triggerReconnect(fmt.Errorf("redis cluster client is nil"))
		return
	}

	ctx, cancel := context.WithTimeout(rcc.ctx, time.Second*5)
	defer cancel()

	// Check cluster nodes health
	if err := client.Ping(ctx).Err(); err != nil {
		rcc.triggerReconnect(err)
		return
	}

	// Additional cluster health check - verify cluster state
	clusterInfo := client.ClusterInfo(ctx)
	if clusterInfo.Err() != nil {
		rcc.triggerReconnect(clusterInfo.Err())
		return
	}

	rcc.mu.Lock()
	rcc.isHealthy = true
	rcc.lastError = nil
	rcc.mu.Unlock()
}

// triggerReconnect triggers reconnection
func (rcc *RedisClusterClient) triggerReconnect(err error) {
	rcc.mu.Lock()
	rcc.isHealthy = false
	rcc.lastError = err
	rcc.mu.Unlock()

	log := logger.FromContext(rcc.ctx)
	log.Errorf("Redis cluster health check failed: %v", err)

	if rcc.onError != nil {
		rcc.onError(err)
	}

	go rcc.reconnect()
}

// executeWithRetry executes a Redis command with retry logic
func (rcc *RedisClusterClient) executeWithRetry(ctx context.Context, cmd func(*redis.ClusterClient) error) error {
	var lastErr error

	for attempt := 0; attempt <= rcc.maxRetries; attempt++ {
		rcc.mu.RLock()
		client := rcc.client
		isHealthy := rcc.isHealthy
		rcc.mu.RUnlock()

		if client == nil || !isHealthy {
			if attempt == 0 {
				// Trigger immediate reconnection on first attempt
				go rcc.reconnect()
			}

			// Wait for potential reconnection
			select {
			case <-time.After(rcc.retryInterval):
			case <-ctx.Done():
				return ctx.Err()
			}
			continue
		}

		if err := cmd(client); err != nil {
			lastErr = err

			// Check if it's a connection error or cluster error
			if isConnectionError(err) || isClusterError(err) {
				rcc.triggerReconnect(err)

				// Wait before retry
				select {
				case <-time.After(rcc.retryInterval):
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

	return fmt.Errorf("redis cluster operation failed after %d attempts, last error: %w", rcc.maxRetries, lastErr)
}

// isClusterError checks if error is cluster-related
func isClusterError(err error) bool {
	if err == nil {
		return false
	}

	errStr := err.Error()
	return contains(errStr, "MOVED") ||
		contains(errStr, "ASK") ||
		contains(errStr, "CLUSTERDOWN") ||
		contains(errStr, "CROSSSLOT") ||
		contains(errStr, "cluster is down") ||
		contains(errStr, "no reachable node")
}

// Basic Redis operations with retry logic - same interface as single client

// Set sets a key-value pair
func (rcc *RedisClusterClient) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return rcc.executeWithRetry(ctx, func(client *redis.ClusterClient) error {
		return client.Set(ctx, key, value, expiration).Err()
	})
}

// Get gets a value by key
func (rcc *RedisClusterClient) Get(ctx context.Context, key string) (string, error) {
	var result string
	err := rcc.executeWithRetry(ctx, func(client *redis.ClusterClient) error {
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
// func (rcc *RedisClusterClient) Del(ctx context.Context, keys ...string) (int64, error) {
// 	var result int64
// 	err := rcc.executeWithRetry(ctx, func(client *redis.ClusterClient) error {
// 		val, err := client.Del(ctx, keys...).Result()
// 		if err != nil {
// 			return err
// 		}
// 		result = val
// 		return nil
// 	})
// 	return result, err
// }

// Exists checks if keys exist
func (rcc *RedisClusterClient) Exists(ctx context.Context, keys ...string) (int64, error) {
	var result int64
	err := rcc.executeWithRetry(ctx, func(client *redis.ClusterClient) error {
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
func (rcc *RedisClusterClient) Expire(ctx context.Context, key string, expiration time.Duration) (bool, error) {
	var result bool
	err := rcc.executeWithRetry(ctx, func(client *redis.ClusterClient) error {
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
func (rcc *RedisClusterClient) Incr(ctx context.Context, key string) (int64, error) {
	var result int64
	err := rcc.executeWithRetry(ctx, func(client *redis.ClusterClient) error {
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
func (rcc *RedisClusterClient) Decr(ctx context.Context, key string) (int64, error) {
	var result int64
	err := rcc.executeWithRetry(ctx, func(client *redis.ClusterClient) error {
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
func (rcc *RedisClusterClient) HSet(ctx context.Context, key string, values ...interface{}) (int64, error) {
	var result int64
	err := rcc.executeWithRetry(ctx, func(client *redis.ClusterClient) error {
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
func (rcc *RedisClusterClient) HGet(ctx context.Context, key, field string) (string, error) {
	var result string
	err := rcc.executeWithRetry(ctx, func(client *redis.ClusterClient) error {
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
func (rcc *RedisClusterClient) HGetAll(ctx context.Context, key string) (map[string]string, error) {
	var result map[string]string
	err := rcc.executeWithRetry(ctx, func(client *redis.ClusterClient) error {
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
func (rcc *RedisClusterClient) LPush(ctx context.Context, key string, values ...interface{}) (int64, error) {
	var result int64
	err := rcc.executeWithRetry(ctx, func(client *redis.ClusterClient) error {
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
func (rcc *RedisClusterClient) RPop(ctx context.Context, key string) (string, error) {
	var result string
	err := rcc.executeWithRetry(ctx, func(client *redis.ClusterClient) error {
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
// func (rcc *RedisClusterClient) Eval(ctx context.Context, script string, keys []string, args ...interface{}) (interface{}, error) {
// 	var result interface{}
// 	err := rcc.executeWithRetry(ctx, func(client *redis.ClusterClient) error {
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
func (rcc *RedisClusterClient) Eval(ctx context.Context, script string, keys []string, args ...interface{}) *redis.Cmd {
	return rcc.client.Eval(ctx, script, keys, args...)
}

// EvalSha executes Lua script
func (rcc *RedisClusterClient) EvalSha(ctx context.Context, sha1 string, keys []string, args ...interface{}) *redis.Cmd {
	return rcc.client.EvalSha(ctx, sha1, keys, args...)
}

// ScriptLoad loads a Lua script
func (rcc *RedisClusterClient) ScriptLoad(ctx context.Context, script string) *redis.StringCmd {
	return rcc.client.ScriptLoad(ctx, script)
}

// ScriptExists checks if scripts exist
func (rcc *RedisClusterClient) ScriptExists(ctx context.Context, hashes ...string) *redis.BoolSliceCmd {
	return rcc.client.ScriptExists(ctx, hashes...)
}

// EvalRO executes Lua script read-only
func (rcc *RedisClusterClient) EvalRO(ctx context.Context, script string, keys []string, args ...interface{}) *redis.Cmd {
	return rcc.client.EvalRO(ctx, script, keys, args...)
}

// EvalShaRO executes Lua script read-only
func (rcc *RedisClusterClient) EvalShaRO(ctx context.Context, sha1 string, keys []string, args ...interface{}) *redis.Cmd {
	return rcc.client.EvalShaRO(ctx, sha1, keys, args...)
}

// Del deletes keys
func (rcc *RedisClusterClient) Del(ctx context.Context, keys ...string) *redis.IntCmd {
	return rcc.client.Del(ctx, keys...)
}

// EvalRO executes Lua script read-only
// func (rcc *RedisClusterClient) EvalRO(ctx context.Context, script string, keys []string, args ...interface{}) (interface{}, error) {
// 	var result interface{}
// 	err := rcc.executeWithRetry(ctx, func(client *redis.ClusterClient) error {
// 		val, err := client.EvalRO(ctx, script, keys, args...).Result()
// 		if err != nil {
// 			return err
// 		}
// 		result = val
// 		return nil
// 	})
// 	return result, err
// }

// EvalShaRO executes Lua script read-only
// func (rcc *RedisClusterClient) EvalShaRO(ctx context.Context, sha1 string, keys []string, args ...interface{}) (interface{}, error) {
// 	var result interface{}
// 	err := rcc.executeWithRetry(ctx, func(client *redis.ClusterClient) error {
// 		val, err := client.EvalShaRO(ctx, sha1, keys, args...).Result()
// 		if err != nil {
// 			return err
// 		}
// 		result = val
// 		return nil
// 	})
// 	return result, err
// }

// Pipeline returns a pipeline for batch operations
func (rcc *RedisClusterClient) Pipeline(ctx context.Context) (redis.Pipeliner, error) {
	rcc.mu.RLock()
	client := rcc.client
	isHealthy := rcc.isHealthy
	rcc.mu.RUnlock()

	if client == nil || !isHealthy {
		return nil, fmt.Errorf("redis cluster client is not available")
	}

	return client.Pipeline(), nil
}

// GetClient returns the underlying Redis cluster client (use with caution)
func (rcc *RedisClusterClient) GetClient() *redis.ClusterClient {
	rcc.mu.RLock()
	defer rcc.mu.RUnlock()
	return rcc.client
}

// IsHealthy returns the health status
func (rcc *RedisClusterClient) IsHealthy() bool {
	rcc.mu.RLock()
	defer rcc.mu.RUnlock()
	return rcc.isHealthy
}

// GetConnectionState returns the connection state
func (rcc *RedisClusterClient) GetConnectionState() ConnectionState {
	rcc.mu.RLock()
	defer rcc.mu.RUnlock()
	return rcc.connState
}

// GetLastError returns the last error
func (rcc *RedisClusterClient) GetLastError() error {
	rcc.mu.RLock()
	defer rcc.mu.RUnlock()
	return rcc.lastError
}

// GetStats returns connection statistics
func (rcc *RedisClusterClient) GetStats() map[string]interface{} {
	rcc.mu.RLock()
	defer rcc.mu.RUnlock()

	stats := map[string]interface{}{
		"is_healthy":       rcc.isHealthy,
		"connection_state": rcc.connState.String(),
		"last_connect":     rcc.lastConnect,
		"cluster_addrs":    rcc.config.ClusterAddrs,
		"is_cluster":       rcc.config.IsCluster,
	}

	if rcc.lastError != nil {
		stats["last_error"] = rcc.lastError.Error()
	}

	if rcc.client != nil {
		// Get cluster info
		ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
		defer cancel()

		clusterInfo := rcc.client.ClusterInfo(ctx).Val()
		stats["cluster_info"] = clusterInfo

		// Get pool stats for each node
		poolStats := rcc.client.PoolStats()
		stats["pool_hits"] = poolStats.Hits
		stats["pool_misses"] = poolStats.Misses
		stats["pool_timeouts"] = poolStats.Timeouts
		stats["pool_total_conns"] = poolStats.TotalConns
		stats["pool_idle_conns"] = poolStats.IdleConns
		stats["pool_stale_conns"] = poolStats.StaleConns
	}

	return stats
}

// GetClusterNodes returns cluster nodes information
func (rcc *RedisClusterClient) GetClusterNodes(ctx context.Context) (string, error) {
	rcc.mu.RLock()
	client := rcc.client
	isHealthy := rcc.isHealthy
	rcc.mu.RUnlock()

	if client == nil || !isHealthy {
		return "", fmt.Errorf("redis cluster client is not available")
	}

	return client.ClusterNodes(ctx).Result()
}

// GetClusterSlots returns cluster slots information
func (rcc *RedisClusterClient) GetClusterSlots(ctx context.Context) ([]redis.ClusterSlot, error) {
	rcc.mu.RLock()
	client := rcc.client
	isHealthy := rcc.isHealthy
	rcc.mu.RUnlock()

	if client == nil || !isHealthy {
		return nil, fmt.Errorf("redis cluster client is not available")
	}

	return client.ClusterSlots(ctx).Result()
}

// Close closes the Redis cluster client
func (rcc *RedisClusterClient) Close() error {
	log := logger.FromContext(rcc.ctx)
	log.Info("Closing Redis cluster client...")

	// Cancel context to stop background goroutines
	rcc.cancel()

	// Signal health check to stop
	close(rcc.stopCh)

	// Wait for goroutines to finish
	rcc.wg.Wait()

	// Close Redis cluster client
	rcc.mu.Lock()
	defer rcc.mu.Unlock()

	if rcc.client != nil {
		err := rcc.client.Close()
		rcc.client = nil
		rcc.isHealthy = false
		rcc.connState = StateDisconnected

		log.Info("Redis cluster client closed")
		return err
	}

	return nil
}
