package redis_client

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"beans/admin/internal/config"
	"beans/admin/internal/logger"
)

// Manager manages Redis clients
type Manager struct {
	clients map[string]CompatibleRedisClient
	mu      sync.RWMutex
	ctx     context.Context
	cancel  context.CancelFunc
}

var (
	globalManager *Manager
	once          sync.Once
)

// InitManager initializes the global Redis manager
func InitManager(ctx context.Context, cfg *config.RedisConfig) error {
	var err error
	once.Do(func() {
		globalManager, err = NewManager(ctx, cfg)
	})
	return err
}

// GetManager returns the global Redis manager
func GetManager() *Manager {
	return globalManager
}

// NewManager creates a new Redis manager
func NewManager(ctx context.Context, cfg *config.RedisConfig) (*Manager, error) {
	managerCtx, cancel := context.WithCancel(ctx)

	manager := &Manager{
		clients: make(map[string]CompatibleRedisClient),
		ctx:     managerCtx,
		cancel:  cancel,
	}

	// Create default client
	if err := manager.CreateClient("default", cfg, nil); err != nil {
		cancel()
		return nil, fmt.Errorf("failed to create default Redis client: %w", err)
	}

	return manager, nil
}

// CreateClient creates a new Redis client
func (m *Manager) CreateClient(name string, cfg *config.RedisConfig, opts *ClientOptions) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.clients[name]; exists {
		return fmt.Errorf("Redis client '%s' already exists", name)
	}

	if opts == nil {
		opts = DefaultClientOptions()

		// Set up default callbacks
		opts.OnConnect = func() {
			log := logger.FromContext(m.ctx)
			log.Infof("Redis client '%s' connected", name)
		}

		opts.OnDisconnect = func(err error) {
			log := logger.FromContext(m.ctx)
			log.Errorf("Redis client '%s' disconnected: %v", name, err)
		}

		opts.OnError = func(err error) {
			log := logger.FromContext(m.ctx)
			log.Errorf("Redis client '%s' error: %v", name, err)
		}
	}

	client, err := NewOwnerRedisClient(cfg, opts)
	if err != nil {
		return fmt.Errorf("failed to create Redis client '%s': %w", name, err)
	}

	m.clients[name] = client
	return nil
}

// GetClient returns a Redis client by name
func (m *Manager) GetClient(name string) (CompatibleRedisClient, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	client, exists := m.clients[name]
	if !exists {
		return nil, fmt.Errorf("Redis client '%s' not found", name)
	}

	return client, nil
}

// GetDefaultClient returns the default Redis client
func (m *Manager) GetDefaultClient() (CompatibleRedisClient, error) {
	return m.GetClient("default")
}

// RemoveClient removes a Redis client
func (m *Manager) RemoveClient(name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	client, exists := m.clients[name]
	if !exists {
		return fmt.Errorf("Redis client '%s' not found", name)
	}

	if err := client.Close(); err != nil {
		return fmt.Errorf("failed to close Redis client '%s': %w", name, err)
	}

	delete(m.clients, name)
	return nil
}

// GetAllClients returns all Redis clients
func (m *Manager) GetAllClients() map[string]CompatibleRedisClient {
	m.mu.RLock()
	defer m.mu.RUnlock()

	clients := make(map[string]CompatibleRedisClient, len(m.clients))
	for name, client := range m.clients {
		clients[name] = client
	}

	return clients
}

// GetStats returns statistics for all clients
func (m *Manager) GetStats() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	stats := make(map[string]interface{})
	for name, client := range m.clients {
		stats[name] = client.GetStats()
	}

	return stats
}

// HealthCheck performs health check on all clients
func (m *Manager) HealthCheck() map[string]bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	health := make(map[string]bool)
	for name, client := range m.clients {
		health[name] = client.IsHealthy()
	}

	return health
}

// Close closes all Redis clients
func (m *Manager) Close() error {
	m.cancel()

	m.mu.Lock()
	defer m.mu.Unlock()

	var lastErr error
	for name, client := range m.clients {
		if err := client.Close(); err != nil {
			lastErr = err
			log := logger.FromContext(m.ctx)
			log.Errorf("Failed to close Redis client '%s': %v", name, err)
		}
	}

	m.clients = make(map[string]CompatibleRedisClient)
	return lastErr
}

// Convenience functions for default client

// GetDefaultRedisClient returns the default Redis client
func GetDefaultRedisClient() (CompatibleRedisClient, error) {
	if globalManager == nil {
		return nil, errors.New("Redis manager not initialized")
	}
	return globalManager.GetDefaultClient()
}

// Set sets a key-value pair using default client
func Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	client, err := GetDefaultRedisClient()
	if err != nil {
		return err
	}
	return client.Set(ctx, key, value, expiration)
}

// Get gets a value by key using default client
func Get(ctx context.Context, key string) (string, error) {
	client, err := GetDefaultRedisClient()
	if err != nil {
		return "", err
	}
	return client.Get(ctx, key)
}

// Del deletes keys using default client
func Del(ctx context.Context, keys ...string) (int64, error) {
	client, err := GetDefaultRedisClient()
	if err != nil {
		return 0, err
	}
	return client.Del(ctx, keys...).Result()
}

// Exists checks if keys exist using default client
func Exists(ctx context.Context, keys ...string) (int64, error) {
	client, err := GetDefaultRedisClient()
	if err != nil {
		return 0, err
	}
	return client.Exists(ctx, keys...)
}

func LuaEval(ctx context.Context, script string, keys []string, args ...interface{}) (interface{}, error) {
	client, err := GetDefaultRedisClient()
	if err != nil {
		return nil, err
	}
	return client.Eval(ctx, script, keys, args...).Result()
}

// func LuaScriptLoad(ctx context.Context, script string) (string, error) {
// 	client, err := GetDefaultRedisClient()
// 	if err != nil {
// 		return "", err
// 	}
// 	return client.ScriptLoad(ctx, script)
// }
