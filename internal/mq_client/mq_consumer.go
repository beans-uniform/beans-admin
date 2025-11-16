package mqclient

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"beans/admin/internal/utils"

	amqp "github.com/rabbitmq/amqp091-go"
)

// MessageHandler defines the handler function for processing messages
type MessageHandler func(ctx context.Context, msg amqp.Delivery) error

// RetryPolicy defines the retry behavior for failed messages
type RetryPolicy struct {
	MaxRetries      int
	InitialInterval time.Duration
	MaxInterval     time.Duration
	Multiplier      float64
}

// DefaultRetryPolicy returns a default retry policy
func DefaultRetryPolicy() *RetryPolicy {
	return &RetryPolicy{
		MaxRetries:      3,
		InitialInterval: 1 * time.Second,
		MaxInterval:     30 * time.Second,
		Multiplier:      2.0,
	}
}

// ConsumerConfig holds configuration options for the consumer
type ConsumerConfig struct {
	Queue           string
	Exchange        string
	RoutingKey      string
	WorkerCount     int
	PrefetchCount   int
	PrefetchSize    int
	AutoAck         bool
	Exclusive       bool
	RetryPolicy     *RetryPolicy
	MessageTimeout  time.Duration
	ShutdownTimeout time.Duration
}

// DefaultConsumerConfig returns default consumer configuration
func DefaultConsumerConfig(queue string) *ConsumerConfig {
	return &ConsumerConfig{
		Queue:           queue,
		Exchange:        "",
		RoutingKey:      "",
		WorkerCount:     5,
		PrefetchCount:   1,
		PrefetchSize:    0,
		AutoAck:         false,
		Exclusive:       false,
		RetryPolicy:     DefaultRetryPolicy(),
		MessageTimeout:  30 * time.Second,
		ShutdownTimeout: 10 * time.Second,
	}
}

// MessageStats holds message processing statistics
type MessageStats struct {
	Processed  int64
	Failed     int64
	Retries    int64
	Rejected   int64
	Processing int64
}

// GetStats returns a copy of current stats
func (s *MessageStats) GetStats() MessageStats {
	return MessageStats{
		Processed:  atomic.LoadInt64(&s.Processed),
		Failed:     atomic.LoadInt64(&s.Failed),
		Retries:    atomic.LoadInt64(&s.Retries),
		Rejected:   atomic.LoadInt64(&s.Rejected),
		Processing: atomic.LoadInt64(&s.Processing),
	}
}

// ErrorType represents different types of errors
type ErrorType int

const (
	ErrorTypeHandler ErrorType = iota
	ErrorTypeNoHandler
	ErrorTypeTimeout
	ErrorTypePanic
	ErrorTypeConnection
)

// ConsumerError wraps errors with additional context
type ConsumerError struct {
	Type       ErrorType
	Message    string
	RoutingKey string
	Err        error
	Timestamp  time.Time
}

func (e *ConsumerError) Error() string {
	return fmt.Sprintf("[%s] routing_key=%s: %s: %v",
		e.Timestamp.Format(time.RFC3339),
		e.RoutingKey,
		e.Message,
		e.Err)
}

// ErrorHandler defines the error handler function
type ErrorHandler func(*ConsumerError)

// Consumer represents a RabbitMQ consumer with advanced features
type Consumer struct {
	conn         *amqp.Connection
	channel      *amqp.Channel
	config       *ConsumerConfig
	handlers     map[string]MessageHandler
	mu           sync.RWMutex
	stopChan     chan struct{}
	isRunning    bool
	stats        MessageStats
	errorHandler ErrorHandler
	wg           sync.WaitGroup
	name         string
}

// NewConsumer creates a new Consumer instance with advanced configuration
func NewConsumer(conn *amqp.Connection, config *ConsumerConfig) (*Consumer, error) {
	if config == nil {
		config = DefaultConsumerConfig("default")
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	if config.Exchange != "" {
		err = ch.ExchangeDeclare(
			config.Exchange,
			"direct",
			true,
			false,
			false,
			false,
			nil,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to declare exchange: %w", err)
		}
	}

	if config.RoutingKey != "" {
		err = ch.QueueBind(
			config.Queue,
			config.RoutingKey,
			config.Exchange,
			false,
			nil,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to bind queue: %w", err)
		}
	}

	_, err = ch.QueueDeclare(
		config.Queue,
		true,
		false,
		false,
		false,
		nil,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to declare queue: %w", err)
	}

	name := utils.GenerateUUID()

	return &Consumer{
		conn:     conn,
		channel:  ch,
		config:   config,
		handlers: make(map[string]MessageHandler),
		stopChan: make(chan struct{}),
		name:     "as_consumer_" + name,
	}, nil
}

// RegisterHandler registers a message handler for a specific routing key
func (c *Consumer) RegisterHandler(routingKey string, handler MessageHandler) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.handlers[routingKey] = handler
}

// UnregisterHandler removes a message handler for a specific routing key
func (c *Consumer) UnregisterHandler(routingKey string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.handlers, routingKey)
}

// SetErrorHandler sets a custom error handler
func (c *Consumer) SetErrorHandler(handler ErrorHandler) {
	c.errorHandler = handler
}

// handleError processes errors with context
func (c *Consumer) handleError(errorType ErrorType, routingKey, message string, err error) {
	consumerErr := &ConsumerError{
		Type:       errorType,
		Message:    message,
		RoutingKey: routingKey,
		Err:        err,
		Timestamp:  time.Now(),
	}

	if c.errorHandler != nil {
		c.errorHandler(consumerErr)
	}
}

// GetStats returns current message processing statistics
func (c *Consumer) GetStats() MessageStats {
	return c.stats.GetStats()
}

// Start begins consuming messages from the queue
func (c *Consumer) Start(ctx context.Context) error {
	c.mu.Lock()
	if c.isRunning {
		c.mu.Unlock()
		return fmt.Errorf("consumer is already running")
	}
	c.isRunning = true
	c.mu.Unlock()

	// Set QoS for fair dispatch
	err := c.channel.Qos(
		c.config.PrefetchCount,
		c.config.PrefetchSize,
		false, // global
	)
	if err != nil {
		return fmt.Errorf("failed to set QoS: %w", err)
	}

	msgs, err := c.channel.Consume(
		c.config.Queue,     // queue
		c.name,             // consumer
		c.config.AutoAck,   // auto-ack
		c.config.Exclusive, // exclusive
		false,              // no-local
		false,              // no-wait
		nil,                // args
	)
	if err != nil {
		return fmt.Errorf("failed to register consumer: %w", err)
	}

	// Start worker goroutines
	for i := 0; i < c.config.WorkerCount; i++ {
		c.wg.Add(1)
		go func(workerID int) {
			defer c.wg.Done()
			c.worker(ctx, workerID, msgs)
		}(i)
	}

	// Monitor for shutdown
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		select {
		case <-ctx.Done():
		case <-c.stopChan:
		}
	}()

	return nil
}

// worker processes messages from the queue with advanced error handling and retry
func (c *Consumer) worker(ctx context.Context, workerID int, msgs <-chan amqp.Delivery) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-c.stopChan:
			return
		case msg, ok := <-msgs:
			if !ok {
				return
			}

			c.processMessage(ctx, msg)
		}
	}
}

// processMessage processes a single message with retry logic
func (c *Consumer) processMessage(ctx context.Context, msg amqp.Delivery) {
	atomic.AddInt64(&c.stats.Processing, 1)
	defer atomic.AddInt64(&c.stats.Processing, -1)

	// Get handler
	c.mu.RLock()
	handler, exists := c.handlers[msg.RoutingKey]
	c.mu.RUnlock()

	if !exists {
		atomic.AddInt64(&c.stats.Rejected, 1)
		c.handleError(ErrorTypeNoHandler, msg.RoutingKey, "no handler registered", nil)
		if !c.config.AutoAck {
			msg.Reject(false) // Don't requeue
		}
		return
	}

	// Process with retry logic
	var lastErr error
	maxRetries := c.config.RetryPolicy.MaxRetries
	interval := c.config.RetryPolicy.InitialInterval

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			atomic.AddInt64(&c.stats.Retries, 1)

			// Wait before retry
			select {
			case <-ctx.Done():
				return
			case <-time.After(interval):
			}

			// Calculate next interval with exponential backoff
			interval = time.Duration(float64(interval) * c.config.RetryPolicy.Multiplier)
			if interval > c.config.RetryPolicy.MaxInterval {
				interval = c.config.RetryPolicy.MaxInterval
			}
		}

		// Process message with timeout and panic recovery
		err := c.processMessageWithTimeout(ctx, handler, msg)
		if err == nil {
			atomic.AddInt64(&c.stats.Processed, 1)
			if !c.config.AutoAck {
				msg.Ack(false)
			}
			return
		}

		lastErr = err
	}

	// All retries exhausted
	atomic.AddInt64(&c.stats.Failed, 1)
	c.handleError(ErrorTypeHandler, msg.RoutingKey, "failed after retries", lastErr)

	if !c.config.AutoAck {
		// Check if we should requeue based on error type
		shouldRequeue := c.shouldRequeueMessage(lastErr)
		msg.Reject(shouldRequeue)
	}
}

// processMessageWithTimeout processes a message with timeout and panic recovery
func (c *Consumer) processMessageWithTimeout(ctx context.Context, handler MessageHandler, msg amqp.Delivery) (err error) {
	// Create timeout context
	msgCtx := ctx
	if c.config.MessageTimeout > 0 {
		var cancel context.CancelFunc
		msgCtx, cancel = context.WithTimeout(ctx, c.config.MessageTimeout)
		defer cancel()
	}

	// Recover from panics
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("handler panicked: %v", r)
			c.handleError(ErrorTypePanic, msg.RoutingKey, "handler panicked", err)
		}
	}()

	// Process message in goroutine to handle timeout properly
	done := make(chan error, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				done <- fmt.Errorf("handler panicked: %v", r)
			}
		}()
		done <- handler(msgCtx, msg)
	}()

	select {
	case err = <-done:
		return err
	case <-msgCtx.Done():
		if msgCtx.Err() == context.DeadlineExceeded {
			c.handleError(ErrorTypeTimeout, msg.RoutingKey, "message processing timeout", msgCtx.Err())
		}
		return msgCtx.Err()
	}
}

// shouldRequeueMessage determines if a message should be requeued based on the error
func (c *Consumer) shouldRequeueMessage(err error) bool {
	// You can implement custom logic here to determine requeue behavior
	// For now, we'll requeue on temporary errors but not on permanent ones
	if err == nil {
		return false
	}

	// Don't requeue timeout errors or panic errors
	if err == context.DeadlineExceeded {
		return false
	}

	// For other errors, requeue (this can be customized)
	return true
}

// Stop gracefully stops the consumer
func (c *Consumer) Stop() error {
	c.mu.Lock()
	if !c.isRunning {
		c.mu.Unlock()
		return nil
	}
	c.isRunning = false
	c.mu.Unlock()

	close(c.stopChan)

	// Wait for workers to finish with timeout
	done := make(chan struct{})
	go func() {
		c.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// All workers stopped gracefully
	case <-time.After(c.config.ShutdownTimeout):
		// Timeout waiting for graceful shutdown
		c.handleError(ErrorTypeConnection, "", "shutdown timeout", fmt.Errorf("workers did not stop within timeout"))
	}

	return c.cleanup()
}

// cleanup performs necessary cleanup operations
func (c *Consumer) cleanup() error {
	if c.channel != nil {
		return c.channel.Close()
	}
	return nil
}

// IsRunning returns whether the consumer is currently running
func (c *Consumer) IsRunning() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.isRunning
}
