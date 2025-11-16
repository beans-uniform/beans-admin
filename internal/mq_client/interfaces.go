package mqclient

import (
	"context"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// AMQPConnection defines the interface for AMQP connections
type AMQPConnection interface {
	// Channel creates a new AMQP channel
	Channel() (*amqp.Channel, error)
	// Close closes the connection
	Close() error
	// IsClosed returns true if the connection is closed
	IsClosed() bool
	// NotifyClose registers a listener for close events
	NotifyClose(c chan *amqp.Error) chan *amqp.Error
}

// AMQPChannel defines the interface for AMQP channels
type AMQPChannel interface {
	// Consume starts consuming messages from a queue
	Consume(queue, consumer string, autoAck, exclusive, noLocal, noWait bool, args amqp.Table) (<-chan amqp.Delivery, error)
	// Publish publishes a message
	Publish(exchange, key string, mandatory, immediate bool, msg amqp.Publishing) error
	// PublishWithContext publishes a message with context
	PublishWithContext(ctx context.Context, exchange, key string, mandatory, immediate bool, msg amqp.Publishing) error
	// PublishWithDeferredConfirmWithContext publishes with deferred confirmation
	PublishWithDeferredConfirmWithContext(ctx context.Context, exchange, key string, mandatory, immediate bool, msg amqp.Publishing) (*amqp.DeferredConfirmation, error)
	// Qos sets quality of service
	Qos(prefetchCount, prefetchSize int, global bool) error
	// Confirm puts the channel in confirm mode
	Confirm(noWait bool) error
	// Close closes the channel
	Close() error
}

// ConnectionManager defines the interface for managing connections
type ConnectionManager interface {
	// Connect establishes a connection
	Connect() error
	// Disconnect closes the connection
	Disconnect() error
	// IsConnected returns true if connected
	IsConnected() bool
	// GetConnection returns the underlying connection
	GetConnection() AMQPConnection
	// HealthCheck performs a health check
	HealthCheck() error
	// GetState returns the current connection state
	GetState() ConnectionState
}

// MessageProducer defines the interface for message producers
type MessageProducer interface {
	// Publish publishes a message
	Publish(ctx context.Context, body []byte, opts PublishOptions) error
	// Close closes the producer
	Close() error
}

// MessageConsumer defines the interface for message consumers
type MessageConsumer interface {
	// Start starts consuming messages
	Start(ctx context.Context) error
	// Stop stops consuming messages
	Stop() error
	// RegisterHandler registers a message handler
	RegisterHandler(routingKey string, handler MessageHandler)
	// UnregisterHandler unregisters a message handler
	UnregisterHandler(routingKey string)
	// SetErrorHandler sets an error handler
	SetErrorHandler(handler ErrorHandler)
	// GetStats returns message processing statistics
	GetStats() MessageStats
	// IsRunning returns true if the consumer is running
	IsRunning() bool
}

// MessageHandler defines the interface for message handlers
type MessageHandlerInterface interface {
	// Handle processes a message
	Handle(ctx context.Context, msg amqp.Delivery) error
	// CanHandle returns true if this handler can process the given routing key
	CanHandle(routingKey string) bool
	// GetRetryPolicy returns the retry policy for this handler
	GetRetryPolicy() *RetryPolicy
}

// ErrorReporter defines the interface for error reporting
type ErrorReporter interface {
	// ReportError reports an error
	ReportError(err *ConsumerError)
	// SetLevel sets the error reporting level
	SetLevel(level ErrorLevel)
}

// ErrorLevel represents error severity levels
type ErrorLevel int

const (
	ErrorLevelDebug ErrorLevel = iota
	ErrorLevelInfo
	ErrorLevelWarn
	ErrorLevelError
	ErrorLevelFatal
)

// String returns a string representation of the error level
func (l ErrorLevel) String() string {
	switch l {
	case ErrorLevelDebug:
		return "debug"
	case ErrorLevelInfo:
		return "info"
	case ErrorLevelWarn:
		return "warn"
	case ErrorLevelError:
		return "error"
	case ErrorLevelFatal:
		return "fatal"
	default:
		return "unknown"
	}
}

// MetricsCollector defines the interface for metrics collection
type MetricsCollector interface {
	// IncrementCounter increments a counter metric
	IncrementCounter(name string, tags map[string]string)
	// UpdateGauge updates a gauge metric
	UpdateGauge(name string, value float64, tags map[string]string)
	// RecordHistogram records a histogram value
	RecordHistogram(name string, value time.Duration, tags map[string]string)
	// RecordTiming records timing information
	RecordTiming(name string, duration time.Duration, tags map[string]string)
}

// HealthChecker defines the interface for health checking
type HealthChecker interface {
	// Check performs a health check
	Check() error
	// GetStatus returns the current health status
	GetStatus() HealthStatus
}

// HealthStatus represents the health status
type HealthStatus struct {
	Healthy   bool
	Message   string
	Timestamp time.Time
	Details   map[string]interface{}
}

// CircuitBreaker defines the interface for circuit breaking
type CircuitBreaker interface {
	// Execute executes a function with circuit breaking
	Execute(fn func() error) error
	// GetState returns the current circuit breaker state
	GetState() CircuitState
	// GetMetrics returns circuit breaker metrics
	GetMetrics() CircuitMetrics
}

// CircuitState represents circuit breaker states
type CircuitState int

const (
	CircuitStateClosed CircuitState = iota
	CircuitStateHalfOpen
	CircuitStateOpen
)

// String returns a string representation of the circuit state
func (s CircuitState) String() string {
	switch s {
	case CircuitStateClosed:
		return "closed"
	case CircuitStateHalfOpen:
		return "half-open"
	case CircuitStateOpen:
		return "open"
	default:
		return "unknown"
	}
}

// CircuitMetrics holds circuit breaker metrics
type CircuitMetrics struct {
	Requests    int64
	Successes   int64
	Failures    int64
	Consecutive int64
	LastFailure time.Time
}

// RetryableError defines an error that supports retry logic
type RetryableError interface {
	error
	// IsRetryable returns true if the error is retryable
	IsRetryable() bool
	// GetRetryAfter returns the duration to wait before retrying
	GetRetryAfter() time.Duration
}

// MessageSerializer defines the interface for message serialization
type MessageSerializer interface {
	// Serialize converts data to bytes
	Serialize(data interface{}) ([]byte, error)
	// Deserialize converts bytes to data
	Deserialize(data []byte, target interface{}) error
	// GetContentType returns the content type for this serializer
	GetContentType() string
}

// MessageValidator defines the interface for message validation
type MessageValidator interface {
	// Validate validates a message
	Validate(msg amqp.Delivery) error
	// GetRequiredHeaders returns required headers
	GetRequiredHeaders() []string
}

// ConnectionPool defines the interface for connection pooling
type ConnectionPool interface {
	// Get gets a connection from the pool
	Get() (AMQPConnection, error)
	// Put returns a connection to the pool
	Put(conn AMQPConnection)
	// Close closes all connections in the pool
	Close() error
	// Size returns the current pool size
	Size() int
	// Available returns the number of available connections
	Available() int
}

// LoadBalancer defines the interface for load balancing
type LoadBalancer interface {
	// SelectEndpoint selects an endpoint for connection
	SelectEndpoint(endpoints []string) (string, error)
	// ReportHealth reports the health of an endpoint
	ReportHealth(endpoint string, healthy bool)
	// GetHealthy returns healthy endpoints
	GetHealthy() []string
}

// MessageMiddleware defines middleware for message processing
type MessageMiddleware interface {
	// Process processes the message through middleware
	Process(ctx context.Context, msg amqp.Delivery, next MessageHandler) error
	// Priority returns the middleware priority (higher = executed first)
	Priority() int
}

// MessageRouter defines the interface for message routing
type MessageRouter interface {
	// Route routes a message to appropriate handlers
	Route(ctx context.Context, msg amqp.Delivery) error
	// RegisterHandler registers a handler for a pattern
	RegisterHandler(pattern string, handler MessageHandler)
	// UnregisterHandler unregisters a handler
	UnregisterHandler(pattern string)
}

// MessageBuffer defines the interface for message buffering
type MessageBuffer interface {
	// Push adds a message to the buffer
	Push(msg amqp.Delivery) error
	// Pop removes and returns a message from the buffer
	Pop() (amqp.Delivery, error)
	// Size returns the current buffer size
	Size() int
	// Clear clears the buffer
	Clear()
}

// BackoffStrategy defines the interface for backoff strategies
type BackoffStrategy interface {
	// NextBackoff calculates the next backoff duration
	NextBackoff(attempt int) time.Duration
	// Reset resets the backoff strategy
	Reset()
}

// ExponentialBackoffStrategy implements exponential backoff
type ExponentialBackoffStrategy struct {
	Initial    time.Duration
	Max        time.Duration
	Multiplier float64
}

// NextBackoff calculates the next backoff duration using exponential strategy
func (e *ExponentialBackoffStrategy) NextBackoff(attempt int) time.Duration {
	if attempt <= 0 {
		return e.Initial
	}

	backoff := e.Initial
	for i := 1; i < attempt; i++ {
		backoff = time.Duration(float64(backoff) * e.Multiplier)
		if backoff > e.Max {
			return e.Max
		}
	}

	return backoff
}

// Reset resets the exponential backoff strategy
func (e *ExponentialBackoffStrategy) Reset() {
	// Nothing to reset for exponential backoff
}

// LinearBackoffStrategy implements linear backoff
type LinearBackoffStrategy struct {
	Initial   time.Duration
	Max       time.Duration
	Increment time.Duration
}

// NextBackoff calculates the next backoff duration using linear strategy
func (l *LinearBackoffStrategy) NextBackoff(attempt int) time.Duration {
	if attempt <= 0 {
		return l.Initial
	}

	backoff := l.Initial + time.Duration(attempt-1)*l.Increment
	if backoff > l.Max {
		return l.Max
	}

	return backoff
}

// Reset resets the linear backoff strategy
func (l *LinearBackoffStrategy) Reset() {
	// Nothing to reset for linear backoff
}
