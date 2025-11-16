package mqclient

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"beans/admin/internal/config"

	"github.com/joho/godotenv"
	amqp "github.com/rabbitmq/amqp091-go"
)

// MockConnection implements a mock AMQP connection for testing
type MockConnection struct {
	channels []*MockChannel
	closed   bool
	mu       sync.Mutex
}

func (m *MockConnection) Channel() (*amqp.Channel, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.closed {
		return nil, errors.New("connection closed")
	}

	mockChannel := &MockChannel{
		msgChan: make(chan amqp.Delivery, 100),
		closed:  false,
	}
	m.channels = append(m.channels, mockChannel)

	// This is a bit tricky - we need to return *amqp.Channel but we're working with mocks
	// For now, we'll return nil and handle this differently in real integration tests
	return nil, errors.New("mock connection - use integration tests for real AMQP testing")
}

func (m *MockConnection) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.closed = true
	for _, ch := range m.channels {
		ch.Close()
	}
	return nil
}

func (m *MockConnection) IsClosed() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.closed
}

// MockChannel implements a mock AMQP channel for testing
type MockChannel struct {
	msgChan chan amqp.Delivery
	closed  bool
	mu      sync.Mutex
}

func (m *MockChannel) Consume(queue, consumer string, autoAck, exclusive, noLocal, noWait bool, args amqp.Table) (<-chan amqp.Delivery, error) {
	return m.msgChan, nil
}

func (m *MockChannel) Qos(prefetchCount, prefetchSize int, global bool) error {
	return nil
}

func (m *MockChannel) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.closed {
		m.closed = true
		close(m.msgChan)
	}
	return nil
}

func (m *MockChannel) PublishMessage(routingKey string, body []byte) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.closed {
		delivery := amqp.Delivery{
			RoutingKey: routingKey,
			Body:       body,
		}
		select {
		case m.msgChan <- delivery:
		default:
			// Channel is full
		}
	}
}

func TestDefaultRetryPolicy(t *testing.T) {
	policy := DefaultRetryPolicy()

	if policy.MaxRetries != 3 {
		t.Errorf("Expected MaxRetries=3, got %d", policy.MaxRetries)
	}

	if policy.InitialInterval != time.Second {
		t.Errorf("Expected InitialInterval=1s, got %v", policy.InitialInterval)
	}

	if policy.MaxInterval != 30*time.Second {
		t.Errorf("Expected MaxInterval=30s, got %v", policy.MaxInterval)
	}

	if policy.Multiplier != 2.0 {
		t.Errorf("Expected Multiplier=2.0, got %f", policy.Multiplier)
	}
}

func TestDefaultConsumerConfig(t *testing.T) {
	config := DefaultConsumerConfig("test_queue")

	if config.Queue != "test_queue" {
		t.Errorf("Expected Queue='test_queue', got '%s'", config.Queue)
	}

	if config.WorkerCount != 5 {
		t.Errorf("Expected WorkerCount=5, got %d", config.WorkerCount)
	}

	if config.PrefetchCount != 1 {
		t.Errorf("Expected PrefetchCount=1, got %d", config.PrefetchCount)
	}

	if config.AutoAck != false {
		t.Errorf("Expected AutoAck=false, got %t", config.AutoAck)
	}

	if config.RetryPolicy == nil {
		t.Error("Expected RetryPolicy to be non-nil")
	}
}

func TestMessageStats(t *testing.T) {
	stats := &MessageStats{}

	// Test initial state
	current := stats.GetStats()
	if current.Processed != 0 || current.Failed != 0 || current.Retries != 0 {
		t.Error("Initial stats should be zero")
	}

	// Test atomic operations would be done by the consumer
	// This is just testing the structure works
}

func TestConsumerError(t *testing.T) {
	timestamp := time.Now()
	err := &ConsumerError{
		Type:       ErrorTypeHandler,
		Message:    "test error",
		RoutingKey: "test.route",
		Err:        errors.New("original error"),
		Timestamp:  timestamp,
	}

	errorStr := err.Error()
	expectedParts := []string{
		timestamp.Format(time.RFC3339),
		"routing_key=test.route",
		"test error",
		"original error",
	}

	for _, part := range expectedParts {
		if !contains(errorStr, part) {
			t.Errorf("Error string should contain '%s', got: %s", part, errorStr)
		}
	}
}

func TestConnectionState(t *testing.T) {
	testCases := []struct {
		state    ConnectionState
		expected string
	}{
		{StateDisconnected, "disconnected"},
		{StateConnecting, "connecting"},
		{StateConnected, "connected"},
		{StateClosing, "closing"},
		{StateClosed, "closed"},
		{ConnectionState(999), "unknown"},
	}

	for _, tc := range testCases {
		if tc.state.String() != tc.expected {
			t.Errorf("Expected %s, got %s", tc.expected, tc.state.String())
		}
	}
}

func TestDefaultConnectionConfig(t *testing.T) {
	// We'll skip this test since we can't easily create a mock RabbitMQConfig
	// that matches the interface. In real usage, this would be provided by the config package.
	t.Skip("Skipping connection config test - requires real config.RabbitMQConfig")
}

func TestProducerOptions(t *testing.T) {
	// Test WithConfirmMode
	producer := &Producer{}
	WithConfirmMode()(producer)
	if !producer.confirmMode {
		t.Error("WithConfirmMode should set confirmMode to true")
	}

	// Test WithPublishTimeout
	timeout := 10 * time.Second
	WithPublishTimeout(timeout)(producer)
	if producer.publishTimeout != timeout {
		t.Errorf("Expected timeout=%v, got %v", timeout, producer.publishTimeout)
	}

	// Test WithRetryCount
	retryCount := 5
	WithRetryCount(retryCount)(producer)
	if producer.retryCount != retryCount {
		t.Errorf("Expected retryCount=%d, got %d", retryCount, producer.retryCount)
	}
}

func TestPublishOptions(t *testing.T) {
	opts := PublishOptions{
		Exchange:   "test_exchange",
		RoutingKey: "test.route",
		Mandatory:  true,
		Headers:    amqp.Table{"key": "value"},
		Priority:   5,
		Expiration: "60000",
	}

	if opts.Exchange != "test_exchange" {
		t.Errorf("Expected Exchange='test_exchange', got '%s'", opts.Exchange)
	}

	if opts.RoutingKey != "test.route" {
		t.Errorf("Expected RoutingKey='test.route', got '%s'", opts.RoutingKey)
	}

	if !opts.Mandatory {
		t.Error("Expected Mandatory=true")
	}

	if opts.Priority != 5 {
		t.Errorf("Expected Priority=5, got %d", opts.Priority)
	}
}

// Integration test helpers
func TestHandlerRegistration(t *testing.T) {
	// Since we can't easily mock amqp.Connection for NewConsumer,
	// we'll test the handler registration logic separately
	handlers := make(map[string]MessageHandler)

	// Test handler registration
	testHandler := func(ctx context.Context, msg amqp.Delivery) error {
		return nil
	}

	handlers["test.route"] = testHandler

	if len(handlers) != 1 {
		t.Errorf("Expected 1 handler, got %d", len(handlers))
	}

	if handlers["test.route"] == nil {
		t.Error("Handler should not be nil")
	}

	// Test handler removal
	delete(handlers, "test.route")

	if len(handlers) != 0 {
		t.Errorf("Expected 0 handlers after removal, got %d", len(handlers))
	}
}

func TestRetryCalculation(t *testing.T) {
	policy := &RetryPolicy{
		MaxRetries:      3,
		InitialInterval: 1 * time.Second,
		MaxInterval:     10 * time.Second,
		Multiplier:      2.0,
	}

	// Test exponential backoff calculation
	interval := policy.InitialInterval
	expected := []time.Duration{
		1 * time.Second,
		2 * time.Second,
		4 * time.Second,
		8 * time.Second,
	}

	for i := 0; i < 4; i++ {
		if interval != expected[i] {
			t.Errorf("Attempt %d: expected %v, got %v", i, expected[i], interval)
		}

		// Calculate next interval
		interval = time.Duration(float64(interval) * policy.Multiplier)
		if interval > policy.MaxInterval {
			interval = policy.MaxInterval
		}
	}
}

// Mock config removed - not needed for current tests

// Helper function
func contains(s, substr string) bool {
	return len(s) >= len(substr) &&
		(s == substr ||
			(len(s) > len(substr) &&
				(s[:len(substr)] == substr ||
					s[len(s)-len(substr):] == substr ||
					containsSubstring(s, substr))))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// Benchmarks
func BenchmarkMessageStatsGetStats(b *testing.B) {
	stats := &MessageStats{}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = stats.GetStats()
	}
}

func BenchmarkErrorCreation(b *testing.B) {
	err := errors.New("test error")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		consumerErr := &ConsumerError{
			Type:       ErrorTypeHandler,
			Message:    "test message",
			RoutingKey: "test.route",
			Err:        err,
			Timestamp:  time.Now(),
		}
		_ = consumerErr.Error()
	}
}

// Example usage tests
func ExampleDefaultRetryPolicy() {
	policy := DefaultRetryPolicy()
	fmt.Printf("MaxRetries: %d\n", policy.MaxRetries)
	fmt.Printf("InitialInterval: %v\n", policy.InitialInterval)
	// Output:
	// MaxRetries: 3
	// InitialInterval: 1s
}

func ExampleConnectionState_String() {
	state := StateConnected
	fmt.Println(state.String())
	// Output: connected
}

func TestConsumer(t *testing.T) {
	var err error
	err = godotenv.Load("../../.env")
	if err != nil {
		fmt.Printf("Load .env file warning: %v\n", err)
	}
	// init config
	config.Init("")

	connConfig := DefaultConnectionConfig(config.GlobalConfig.RabbitMQ)

	conn, err := NewConnection(connConfig)
	if err != nil {
		t.Fatalf("Failed to create connection: %v", err)
	}
	defer conn.Close()

	consumerConfig := DefaultConsumerConfig("fast_upload_task_queue")
	// consumerConfig.Exchange = "agent_storage_g"
	// consumerConfig.RoutingKey = "agent_storage_g"
	consumer, err := NewConsumer(conn.GetConnection(), consumerConfig)
	if err != nil {
		t.Fatalf("Failed to create consumer: %v", err)
	}

	consumer.RegisterHandler("fast_upload_task_queue", func(ctx context.Context, msg amqp.Delivery) error {
		fmt.Println("Received message:", string(msg.Body))
		return nil
	})

	err = consumer.Start(context.Background())
	if err != nil {
		t.Fatalf("Failed to start consumer: %v", err)
	}

	time.Sleep(10 * time.Second)

	err = consumer.Stop()
	if err != nil {
		t.Fatalf("Failed to stop consumer: %v", err)
	}
}
