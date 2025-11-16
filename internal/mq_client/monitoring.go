package mqclient

import (
	"context"
	"fmt"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"beans/admin/internal/logger"
)

// DefaultMetricsCollector implements MetricsCollector interface
type DefaultMetricsCollector struct {
	counters   map[string]*int64
	gauges     map[string]*float64
	histograms map[string][]time.Duration
	mu         sync.RWMutex
}

// NewDefaultMetricsCollector creates a new metrics collector
func NewDefaultMetricsCollector() *DefaultMetricsCollector {
	return &DefaultMetricsCollector{
		counters:   make(map[string]*int64),
		gauges:     make(map[string]*float64),
		histograms: make(map[string][]time.Duration),
	}
}

// IncrementCounter increments a counter metric
func (m *DefaultMetricsCollector) IncrementCounter(name string, tags map[string]string) {
	key := m.buildKey(name, tags)

	m.mu.Lock()
	counter, exists := m.counters[key]
	if !exists {
		counter = new(int64)
		m.counters[key] = counter
	}
	m.mu.Unlock()

	atomic.AddInt64(counter, 1)
}

// UpdateGauge updates a gauge metric
func (m *DefaultMetricsCollector) UpdateGauge(name string, value float64, tags map[string]string) {
	key := m.buildKey(name, tags)

	m.mu.Lock()
	gauge, exists := m.gauges[key]
	if !exists {
		gauge = new(float64)
		m.gauges[key] = gauge
	}
	*gauge = value
	m.mu.Unlock()
}

// RecordHistogram records a histogram value
func (m *DefaultMetricsCollector) RecordHistogram(name string, value time.Duration, tags map[string]string) {
	key := m.buildKey(name, tags)

	m.mu.Lock()
	hist, exists := m.histograms[key]
	if !exists {
		hist = make([]time.Duration, 0, 1000) // Pre-allocate for performance
	}

	// Keep only last 1000 values to prevent memory leak
	if len(hist) >= 1000 {
		copy(hist, hist[1:])
		hist = hist[:999]
	}

	hist = append(hist, value)
	m.histograms[key] = hist
	m.mu.Unlock()
}

// RecordTiming records timing information
func (m *DefaultMetricsCollector) RecordTiming(name string, duration time.Duration, tags map[string]string) {
	m.RecordHistogram(name+"_timing", duration, tags)
}

// GetCounterValue returns the current counter value
func (m *DefaultMetricsCollector) GetCounterValue(name string, tags map[string]string) int64 {
	key := m.buildKey(name, tags)

	m.mu.RLock()
	defer m.mu.RUnlock()

	if counter, exists := m.counters[key]; exists {
		return atomic.LoadInt64(counter)
	}
	return 0
}

// GetGaugeValue returns the current gauge value
func (m *DefaultMetricsCollector) GetGaugeValue(name string, tags map[string]string) float64 {
	key := m.buildKey(name, tags)

	m.mu.RLock()
	defer m.mu.RUnlock()

	if gauge, exists := m.gauges[key]; exists {
		return *gauge
	}
	return 0
}

// buildKey builds a metric key from name and tags
func (m *DefaultMetricsCollector) buildKey(name string, tags map[string]string) string {
	key := name
	if len(tags) > 0 {
		key += "{"
		first := true
		for k, v := range tags {
			if !first {
				key += ","
			}
			key += fmt.Sprintf("%s=%s", k, v)
			first = false
		}
		key += "}"
	}
	return key
}

// LoggingErrorReporter implements ErrorReporter with logging
type LoggingErrorReporter struct {
	level ErrorLevel
}

// NewLoggingErrorReporter creates a new logging error reporter
func NewLoggingErrorReporter() *LoggingErrorReporter {
	return &LoggingErrorReporter{
		level: ErrorLevelError,
	}
}

// ReportError reports an error using the logger
func (l *LoggingErrorReporter) ReportError(err *ConsumerError) {
	errorLevel := l.getLogLevel(err.Type)

	message := fmt.Sprintf("[%s] MQ %s: routing_key=%s, message=%s",
		err.Timestamp.Format(time.RFC3339),
		errorLevel.String(),
		err.RoutingKey,
		err.Message)

	if err.Err != nil {
		message += fmt.Sprintf(", original_error=%v", err.Err)
	}

	// Use standard log package
	logger.Infof(message)
}

// SetLevel sets the minimum error level to report
func (l *LoggingErrorReporter) SetLevel(level ErrorLevel) {
	l.level = level
}

// getLogLevel maps error types to log levels
func (l *LoggingErrorReporter) getLogLevel(errorType ErrorType) ErrorLevel {
	switch errorType {
	case ErrorTypeHandler:
		return ErrorLevelError
	case ErrorTypeNoHandler:
		return ErrorLevelWarn
	case ErrorTypeTimeout:
		return ErrorLevelWarn
	case ErrorTypePanic:
		return ErrorLevelError
	case ErrorTypeConnection:
		return ErrorLevelError
	default:
		return ErrorLevelError
	}
}

// InstrumentedConsumer wraps a consumer with monitoring
type InstrumentedConsumer struct {
	consumer      MessageConsumer
	metrics       MetricsCollector
	errorReporter ErrorReporter
	startTime     time.Time
}

// NewInstrumentedConsumer creates a new instrumented consumer
func NewInstrumentedConsumer(consumer MessageConsumer, metrics MetricsCollector, errorReporter ErrorReporter) *InstrumentedConsumer {
	return &InstrumentedConsumer{
		consumer:      consumer,
		metrics:       metrics,
		errorReporter: errorReporter,
	}
}

// Start starts the consumer with monitoring
func (i *InstrumentedConsumer) Start(ctx context.Context) error {
	i.startTime = time.Now()

	log.Printf("Starting MQ Consumer at %v", i.startTime)

	i.metrics.IncrementCounter("consumer.start", nil)

	// Wrap the original error handler to include monitoring
	originalErrorHandler := i.consumer.(*Consumer).errorHandler
	i.consumer.SetErrorHandler(func(err *ConsumerError) {
		// Report to monitoring
		if i.errorReporter != nil {
			i.errorReporter.ReportError(err)
		}

		// Update metrics
		tags := map[string]string{
			"error_type":  fmt.Sprintf("%d", err.Type),
			"routing_key": err.RoutingKey,
		}
		i.metrics.IncrementCounter("consumer.error", tags)

		// Call original handler if it exists
		if originalErrorHandler != nil {
			originalErrorHandler(err)
		}
	})

	// Start a background goroutine to report metrics periodically
	go i.reportMetricsPeriodically(ctx)

	err := i.consumer.Start(ctx)
	if err != nil {
		i.metrics.IncrementCounter("consumer.start_error", nil)
		log.Printf("Failed to start MQ Consumer: %v", err)
	}

	return err
}

// Stop stops the consumer
func (i *InstrumentedConsumer) Stop() error {
	startTime := time.Now()

	log.Println("Stopping MQ Consumer")

	err := i.consumer.Stop()

	stopDuration := time.Since(startTime)
	uptime := time.Since(i.startTime)

	if err != nil {
		i.metrics.IncrementCounter("consumer.stop_error", nil)
		log.Printf("Failed to stop MQ Consumer: %v (stop_duration: %v, uptime: %v)",
			err, stopDuration, uptime)
	} else {
		i.metrics.IncrementCounter("consumer.stop", nil)
		log.Printf("MQ Consumer stopped successfully (stop_duration: %v, uptime: %v)",
			stopDuration, uptime)
	}

	i.metrics.RecordTiming("consumer.uptime", uptime, nil)

	return err
}

// reportMetricsPeriodically reports metrics every minute
func (i *InstrumentedConsumer) reportMetricsPeriodically(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			i.reportCurrentStats()
		}
	}
}

// reportCurrentStats reports current consumer statistics
func (i *InstrumentedConsumer) reportCurrentStats() {
	stats := i.consumer.GetStats()

	// Update gauge metrics
	i.metrics.UpdateGauge("consumer.processed", float64(stats.Processed), nil)
	i.metrics.UpdateGauge("consumer.failed", float64(stats.Failed), nil)
	i.metrics.UpdateGauge("consumer.retries", float64(stats.Retries), nil)
	i.metrics.UpdateGauge("consumer.rejected", float64(stats.Rejected), nil)
	i.metrics.UpdateGauge("consumer.processing", float64(stats.Processing), nil)

	// Log current stats
	logger.Infof("MQ Consumer Stats: processed=%d, failed=%d, retries=%d, rejected=%d, processing=%d",
		stats.Processed, stats.Failed, stats.Retries, stats.Rejected, stats.Processing)
}

// Delegate methods to the wrapped consumer
func (i *InstrumentedConsumer) RegisterHandler(routingKey string, handler MessageHandler) {
	i.consumer.RegisterHandler(routingKey, handler)
	logger.Infof("Handler registered: %s", routingKey)
}

func (i *InstrumentedConsumer) UnregisterHandler(routingKey string) {
	i.consumer.UnregisterHandler(routingKey)
	logger.Infof("Handler unregistered: %s", routingKey)
}

func (i *InstrumentedConsumer) SetErrorHandler(handler ErrorHandler) {
	// We override this to maintain our instrumentation
	// Store the handler but don't pass it directly
}

func (i *InstrumentedConsumer) GetStats() MessageStats {
	return i.consumer.GetStats()
}

func (i *InstrumentedConsumer) IsRunning() bool {
	return i.consumer.IsRunning()
}

// InstrumentedProducer wraps a producer with monitoring
type InstrumentedProducer struct {
	producer      MessageProducer
	metrics       MetricsCollector
	errorReporter ErrorReporter
	logger        logger.Logger
}

// NewInstrumentedProducer creates a new instrumented producer
func NewInstrumentedProducer(producer MessageProducer, metrics MetricsCollector, errorReporter ErrorReporter) *InstrumentedProducer {
	return &InstrumentedProducer{
		producer:      producer,
		metrics:       metrics,
		errorReporter: errorReporter,
	}
}

// Publish publishes a message with monitoring
func (i *InstrumentedProducer) Publish(ctx context.Context, body []byte, opts PublishOptions) error {
	start := time.Now()

	tags := map[string]string{
		"exchange":    opts.Exchange,
		"routing_key": opts.RoutingKey,
	}

	logger.Infof("Publishing message: exchange=%s, routing_key=%s, body_size=%d",
		opts.Exchange, opts.RoutingKey, len(body))

	i.metrics.IncrementCounter("producer.publish_attempt", tags)

	err := i.producer.Publish(ctx, body, opts)

	duration := time.Since(start)
	i.metrics.RecordTiming("producer.publish_duration", duration, tags)

	if err != nil {
		i.metrics.IncrementCounter("producer.publish_error", tags)
		logger.Errorf("Failed to publish message: exchange=%s, routing_key=%s, error=%s, duration=%v",
			opts.Exchange, opts.RoutingKey, err.Error(), duration)
	} else {
		i.metrics.IncrementCounter("producer.publish_success", tags)
		logger.Infof("Message published successfully: exchange=%s, routing_key=%s, duration=%v",
			opts.Exchange, opts.RoutingKey, duration)
	}

	return err
}

// Close closes the producer
func (i *InstrumentedProducer) Close() error {
	i.logger.Info(context.Background(), "Closing MQ Producer")

	err := i.producer.Close()
	if err != nil {
		i.metrics.IncrementCounter("producer.close_error", nil)
		logger.Errorf("Failed to close producer: %v", err)
	} else {
		i.metrics.IncrementCounter("producer.close", nil)
		i.logger.Info(context.Background(), "Producer closed successfully")
	}

	return err
}

// InstrumentedConnection wraps a connection with monitoring
type InstrumentedConnection struct {
	connection ConnectionManager
	metrics    MetricsCollector
	logger     logger.Logger
}

// NewInstrumentedConnection creates a new instrumented connection
func NewInstrumentedConnection(connection ConnectionManager, metrics MetricsCollector) *InstrumentedConnection {
	return &InstrumentedConnection{
		connection: connection,
		metrics:    metrics,
	}
}

// Connect connects with monitoring
func (i *InstrumentedConnection) Connect() error {
	start := time.Now()

	i.logger.Info(context.Background(), "Connecting to MQ")
	i.metrics.IncrementCounter("connection.connect_attempt", nil)

	err := i.connection.Connect()

	duration := time.Since(start)
	i.metrics.RecordTiming("connection.connect_duration", duration, nil)

	if err != nil {
		i.metrics.IncrementCounter("connection.connect_error", nil)
		logger.Errorf("Failed to connect to MQ: %v, duration=%v", err, duration)
	} else {
		i.metrics.IncrementCounter("connection.connect_success", nil)
		logger.Infof("Connected to MQ successfully, duration=%v", duration)
	}

	return err
}

// Disconnect disconnects with monitoring
func (i *InstrumentedConnection) Disconnect() error {
	start := time.Now()

	i.logger.Info(context.Background(), "Disconnecting from MQ")

	err := i.connection.Disconnect()

	duration := time.Since(start)
	i.metrics.RecordTiming("connection.disconnect_duration", duration, nil)

	if err != nil {
		i.metrics.IncrementCounter("connection.disconnect_error", nil)
		logger.Errorf("Failed to disconnect from MQ: %v, duration=%v", err, duration)
	} else {
		i.metrics.IncrementCounter("connection.disconnect_success", nil)
		logger.Infof("Disconnected from MQ successfully, duration=%v", duration)
	}

	return err
}

// IsConnected checks connection status
func (i *InstrumentedConnection) IsConnected() bool {
	connected := i.connection.IsConnected()

	if connected {
		i.metrics.UpdateGauge("connection.status", 1, nil)
	} else {
		i.metrics.UpdateGauge("connection.status", 0, nil)
	}

	return connected
}

// Delegate other methods
func (i *InstrumentedConnection) GetConnection() AMQPConnection {
	return i.connection.GetConnection()
}

func (i *InstrumentedConnection) HealthCheck() error {
	start := time.Now()
	err := i.connection.HealthCheck()
	duration := time.Since(start)

	i.metrics.RecordTiming("connection.health_check_duration", duration, nil)

	if err != nil {
		i.metrics.IncrementCounter("connection.health_check_error", nil)
	} else {
		i.metrics.IncrementCounter("connection.health_check_success", nil)
	}

	return err
}

func (i *InstrumentedConnection) GetState() ConnectionState {
	state := i.connection.GetState()

	tags := map[string]string{
		"state": state.String(),
	}
	i.metrics.UpdateGauge("connection.state", float64(state), tags)

	return state
}
