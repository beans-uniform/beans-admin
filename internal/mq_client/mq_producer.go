package mqclient

import (
	"context"
	"fmt"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Producer represents a RabbitMQ producer
type Producer struct {
	conn           *amqp.Connection
	channel        *amqp.Channel
	mu             sync.RWMutex
	closed         bool
	confirmMode    bool
	publishTimeout time.Duration
	retryCount     int
}

// ProducerOption defines configuration options for Producer
type ProducerOption func(*Producer)

// WithConfirmMode enables confirm mode for reliable publishing
func WithConfirmMode() ProducerOption {
	return func(p *Producer) {
		p.confirmMode = true
	}
}

// WithPublishTimeout sets the timeout for publishing messages
func WithPublishTimeout(timeout time.Duration) ProducerOption {
	return func(p *Producer) {
		p.publishTimeout = timeout
	}
}

// WithRetryCount sets the retry count for failed publishes
func WithRetryCount(count int) ProducerOption {
	return func(p *Producer) {
		p.retryCount = count
	}
}

// NewProducer creates a new Producer instance
func NewProducer(conn *amqp.Connection, opts ...ProducerOption) (*Producer, error) {
	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	producer := &Producer{
		conn:           conn,
		channel:        ch,
		publishTimeout: 30 * time.Second,
		retryCount:     3,
	}

	// Apply options
	for _, opt := range opts {
		opt(producer)
	}

	// Enable confirm mode if requested
	if producer.confirmMode {
		if err := ch.Confirm(false); err != nil {
			ch.Close()
			return nil, fmt.Errorf("failed to put channel into confirm mode: %w", err)
		}
	}

	return producer, nil
}

// PublishOptions defines options for publishing messages
type PublishOptions struct {
	Exchange   string
	RoutingKey string
	Mandatory  bool
	Immediate  bool
	Headers    amqp.Table
	Priority   uint8
	Expiration string
}

func (p *Producer) DeclareQueue(name string) error {
	_, err := p.channel.QueueDeclare(
		name,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to declare queue: %w", err)
	}
	return nil
}

// Publish publishes a message to the specified exchange with retry mechanism
func (p *Producer) Publish(ctx context.Context, body []byte, opts PublishOptions) error {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if p.closed {
		return fmt.Errorf("producer is closed")
	}

	publishing := amqp.Publishing{
		ContentType:  "application/json",
		Body:         body,
		Timestamp:    time.Now(),
		Headers:      opts.Headers,
		Priority:     opts.Priority,
		Expiration:   opts.Expiration,
		DeliveryMode: amqp.Persistent, // Make messages persistent by default
	}

	var lastErr error
	for attempt := 0; attempt <= p.retryCount; attempt++ {
		if attempt > 0 {
			// Exponential backoff
			backoff := time.Duration(attempt*attempt) * 100 * time.Millisecond
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
		}

		err := p.publishWithTimeout(ctx, opts.Exchange, opts.RoutingKey, opts.Mandatory, opts.Immediate, publishing)
		if err == nil {
			return nil
		}

		lastErr = err
	}

	return fmt.Errorf("failed to publish after %d attempts: %w", p.retryCount+1, lastErr)
}

// publishWithTimeout publishes a message with timeout support
func (p *Producer) publishWithTimeout(ctx context.Context, exchange, key string, mandatory, immediate bool, msg amqp.Publishing) error {
	if p.confirmMode {
		// Use confirm mode for reliable publishing
		confirm, err := p.channel.PublishWithDeferredConfirmWithContext(
			ctx,
			exchange,
			key,
			mandatory,
			immediate,
			msg,
		)
		if err != nil {
			return fmt.Errorf("failed to publish with confirm: %w", err)
		}

		// Wait for confirmation with timeout
		timeout := p.publishTimeout
		if deadline, ok := ctx.Deadline(); ok {
			if remaining := time.Until(deadline); remaining < timeout {
				timeout = remaining
			}
		}

		select {
		case <-confirm.Done():
			if !confirm.Acked() {
				return fmt.Errorf("message was not confirmed by broker")
			}
			return nil
		case <-time.After(timeout):
			return fmt.Errorf("timeout waiting for publish confirmation")
		case <-ctx.Done():
			return ctx.Err()
		}
	} else {
		// Simple publish without confirmation
		return p.channel.PublishWithContext(
			ctx,
			exchange,
			key,
			mandatory,
			immediate,
			msg,
		)
	}
}

// Close closes the producer and its channel
func (p *Producer) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		return nil
	}

	p.closed = true

	if p.channel != nil {
		return p.channel.Close()
	}

	return nil
}
