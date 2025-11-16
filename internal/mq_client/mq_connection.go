package mqclient

import (
	"context"
	"fmt"
	"sync"
	"time"

	"beans/admin/internal/config"

	amqp "github.com/rabbitmq/amqp091-go"
)

// ConnectionState represents the current state of the connection
type ConnectionState int

const (
	StateDisconnected ConnectionState = iota
	StateConnecting
	StateConnected
	StateClosing
	StateClosed
)

// String returns a string representation of the connection state
func (s ConnectionState) String() string {
	switch s {
	case StateDisconnected:
		return "disconnected"
	case StateConnecting:
		return "connecting"
	case StateConnected:
		return "connected"
	case StateClosing:
		return "closing"
	case StateClosed:
		return "closed"
	default:
		return "unknown"
	}
}

// ConnectionConfig holds configuration for the connection
type ConnectionConfig struct {
	*config.RabbitMQConfig
	MaxRetries        int
	RetryInterval     time.Duration
	HeartbeatInterval time.Duration
	ConnectionTimeout time.Duration
	EnableAutoRecover bool
}

// DefaultConnectionConfig returns default configuration
func DefaultConnectionConfig(mqConfig *config.RabbitMQConfig) *ConnectionConfig {
	return &ConnectionConfig{
		RabbitMQConfig:    mqConfig,
		MaxRetries:        5,
		RetryInterval:     5 * time.Second,
		HeartbeatInterval: 10 * time.Second,
		ConnectionTimeout: 30 * time.Second,
		EnableAutoRecover: true,
	}
}

// Connection represents a managed RabbitMQ connection
type Connection struct {
	config        *ConnectionConfig
	conn          *amqp.Connection
	state         ConnectionState
	mu            sync.RWMutex
	closeNotify   chan *amqp.Error
	reconnectChan chan struct{}
	ctx           context.Context
	cancel        context.CancelFunc
	wg            sync.WaitGroup

	// Connection event callbacks
	onConnect    func()
	onDisconnect func(error)
	onReconnect  func()
}

// ConnectionOption defines configuration options for Connection
type ConnectionOption func(*Connection)

// WithOnConnect sets callback for successful connections
func WithOnConnect(callback func()) ConnectionOption {
	return func(c *Connection) {
		c.onConnect = callback
	}
}

// WithOnDisconnect sets callback for disconnections
func WithOnDisconnect(callback func(error)) ConnectionOption {
	return func(c *Connection) {
		c.onDisconnect = callback
	}
}

// WithOnReconnect sets callback for successful reconnections
func WithOnReconnect(callback func()) ConnectionOption {
	return func(c *Connection) {
		c.onReconnect = callback
	}
}

// NewConnection creates a new managed Connection instance
func NewConnection(config *ConnectionConfig, opts ...ConnectionOption) (*Connection, error) {
	if config == nil {
		return nil, fmt.Errorf("config cannot be nil")
	}

	ctx, cancel := context.WithCancel(context.Background())

	conn := &Connection{
		config:        config,
		state:         StateDisconnected,
		reconnectChan: make(chan struct{}, 1),
		ctx:           ctx,
		cancel:        cancel,
	}

	// Apply options
	for _, opt := range opts {
		opt(conn)
	}

	// Establish initial connection
	if err := conn.connect(); err != nil {
		cancel()
		return nil, fmt.Errorf("failed to establish initial connection: %w", err)
	}

	// Start connection monitor if auto recovery is enabled
	if config.EnableAutoRecover {
		conn.wg.Add(1)
		go conn.connectionMonitor()
	}

	return conn, nil
}

// connect establishes a connection to RabbitMQ
func (c *Connection) connect() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.state == StateConnected || c.state == StateConnecting {
		return nil
	}

	c.state = StateConnecting

	connectUrl := fmt.Sprintf("amqp://%s:%s@%s/",
		c.config.UserName,
		c.config.Password,
		c.config.Host)

	// Set up connection config
	amqpConfig := amqp.Config{
		Heartbeat: c.config.HeartbeatInterval,
		Vhost:     c.config.VirtualHost,
		Locale:    "en_US",
	}

	conn, err := amqp.DialConfig(connectUrl, amqpConfig)
	if err != nil {
		c.state = StateDisconnected
		return fmt.Errorf("failed to dial: %w", err)
	}

	c.conn = conn
	c.state = StateConnected
	c.closeNotify = make(chan *amqp.Error)
	c.conn.NotifyClose(c.closeNotify)

	// Call onConnect callback
	if c.onConnect != nil {
		c.onConnect()
	}

	return nil
}

// connectionMonitor monitors the connection and handles reconnections
func (c *Connection) connectionMonitor() {
	defer c.wg.Done()

	for {
		select {
		case <-c.ctx.Done():
			return

		case err := <-c.closeNotify:
			if err != nil {
				// Connection was closed unexpectedly
				c.setState(StateDisconnected)

				if c.onDisconnect != nil {
					c.onDisconnect(err)
				}

				// Attempt to reconnect
				c.attemptReconnect()
			}

		case <-c.reconnectChan:
			c.attemptReconnect()
		}
	}
}

// attemptReconnect attempts to reconnect with exponential backoff
func (c *Connection) attemptReconnect() {
	backoff := c.config.RetryInterval
	maxBackoff := 5 * time.Minute

	for attempt := 1; attempt <= c.config.MaxRetries; attempt++ {
		select {
		case <-c.ctx.Done():
			return
		case <-time.After(backoff):
		}

		if err := c.connect(); err == nil {
			// Successful reconnection
			if c.onReconnect != nil {
				c.onReconnect()
			}
			return
		}

		// Exponential backoff with jitter
		backoff = time.Duration(float64(backoff) * 1.5)
		if backoff > maxBackoff {
			backoff = maxBackoff
		}
	}

	// Failed to reconnect after max retries
	c.setState(StateClosed)
}

// setState safely updates the connection state
func (c *Connection) setState(state ConnectionState) {
	c.mu.Lock()
	c.state = state
	c.mu.Unlock()
}

// GetState returns the current connection state
func (c *Connection) GetState() ConnectionState {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.state
}

// HealthCheck performs a health check on the connection
func (c *Connection) HealthCheck() error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if c.conn == nil || c.state != StateConnected {
		return fmt.Errorf("connection is not established")
	}

	if c.conn.IsClosed() {
		return fmt.Errorf("connection is closed")
	}

	return nil
}

// Reconnect triggers a manual reconnection attempt
func (c *Connection) Reconnect() {
	select {
	case c.reconnectChan <- struct{}{}:
	default:
		// Channel is full, reconnection already pending
	}
}

// GetConnection returns the underlying AMQP connection
// Note: This should be used carefully as the connection might be replaced during reconnection
func (c *Connection) GetConnection() *amqp.Connection {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.conn
}

// IsConnected returns true if the connection is established and healthy
func (c *Connection) IsConnected() bool {
	return c.HealthCheck() == nil
}

// Close gracefully closes the connection and stops the monitor
func (c *Connection) Close() error {
	c.mu.Lock()
	if c.state == StateClosed || c.state == StateClosing {
		c.mu.Unlock()
		return nil
	}
	c.state = StateClosing
	c.mu.Unlock()

	// Cancel the context to stop the monitor
	c.cancel()

	// Wait for the monitor to stop
	c.wg.Wait()

	c.mu.Lock()
	defer c.mu.Unlock()

	var err error
	if c.conn != nil && !c.conn.IsClosed() {
		err = c.conn.Close()
	}

	c.state = StateClosed
	return err
}
