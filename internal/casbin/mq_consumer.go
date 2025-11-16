package casbin

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"beans/admin/internal/logger"
)

// MQ interfaces (compatible with internal/mq_client)
type Consumer interface {
	Consume(queueName, consumerTag string, autoAck bool) (<-chan Delivery, error)
	Cancel() error
}

type Producer interface {
	Publish(exchange, routingKey string, mandatory, immediate bool, body []byte, headers map[string]interface{}) error
}

type Delivery interface {
	Body() []byte
	Ack(multiple bool) error
	Nack(multiple, requeue bool) error
}

// MQConsumer consumes permission update events from message queue
type MQConsumer struct {
	updater   *Updater
	consumer  Consumer
	ctx       context.Context
	cancel    context.CancelFunc
	wg        sync.WaitGroup
	isRunning bool
	runMutex  sync.RWMutex
}

// MQConsumerConfig configures the MQ consumer
type MQConsumerConfig struct {
	QueueName    string // Queue name to consume from
	ExchangeName string // Exchange name
	RoutingKey   string // Routing key
	ConsumerTag  string // Consumer tag
	AutoAck      bool   // Auto acknowledge messages
}

// DefaultMQConsumerConfig returns default MQ consumer configuration
func DefaultMQConsumerConfig() MQConsumerConfig {
	return MQConsumerConfig{
		QueueName:    "casbin.permission.updates",
		ExchangeName: "casbin.exchange",
		RoutingKey:   "casbin.update.*",
		ConsumerTag:  "casbin-consumer",
		AutoAck:      false,
	}
}

// NewMQConsumer creates a new MQ consumer for permission updates
func NewMQConsumer(updater *Updater, consumer Consumer) *MQConsumer {
	ctx, cancel := context.WithCancel(context.Background())
	return &MQConsumer{
		updater:  updater,
		consumer: consumer,
		ctx:      ctx,
		cancel:   cancel,
	}
}

// Start starts consuming messages from MQ
func (mc *MQConsumer) Start(config MQConsumerConfig) error {
	mc.runMutex.Lock()
	if mc.isRunning {
		mc.runMutex.Unlock()
		return fmt.Errorf("MQ consumer already running")
	}
	mc.isRunning = true
	mc.runMutex.Unlock()

	log := logger.FromContext(mc.ctx)
	log.Infof("Starting Casbin MQ consumer: queue=%s", config.QueueName)

	// Start consuming
	deliveries, err := mc.consumer.Consume(
		config.QueueName,
		config.ConsumerTag,
		config.AutoAck,
	)
	if err != nil {
		mc.runMutex.Lock()
		mc.isRunning = false
		mc.runMutex.Unlock()
		return fmt.Errorf("failed to start consuming: %w", err)
	}

	mc.wg.Add(1)
	go mc.handleMessages(deliveries, config.AutoAck)

	return nil
}

// Stop stops the MQ consumer
func (mc *MQConsumer) Stop() error {
	mc.runMutex.Lock()
	if !mc.isRunning {
		mc.runMutex.Unlock()
		return nil
	}
	mc.runMutex.Unlock()

	log := logger.FromContext(mc.ctx)
	log.Info("Stopping Casbin MQ consumer")

	mc.cancel()

	// Cancel consumer
	if err := mc.consumer.Cancel(); err != nil {
		log.Errorf("Failed to cancel consumer: %v", err)
	}

	mc.wg.Wait()

	mc.runMutex.Lock()
	mc.isRunning = false
	mc.runMutex.Unlock()

	log.Info("Casbin MQ consumer stopped")
	return nil
}

// IsRunning returns whether the consumer is running
func (mc *MQConsumer) IsRunning() bool {
	mc.runMutex.RLock()
	defer mc.runMutex.RUnlock()
	return mc.isRunning
}

// handleMessages handles incoming messages from MQ
func (mc *MQConsumer) handleMessages(deliveries <-chan Delivery, autoAck bool) {
	defer mc.wg.Done()

	log := logger.FromContext(mc.ctx)

	for {
		select {
		case <-mc.ctx.Done():
			log.Info("MQ consumer message handler stopped")
			return

		case delivery, ok := <-deliveries:
			if !ok {
				log.Info("MQ consumer delivery channel closed")
				return
			}

			if err := mc.processMessage(delivery); err != nil {
				log.Errorf("Failed to process message: %v", err)
				if !autoAck {
					delivery.Nack(false, true) // Requeue on error
				}
			} else {
				if !autoAck {
					delivery.Ack(false)
				}
			}
		}
	}
}

// processMessage processes a single message
func (mc *MQConsumer) processMessage(delivery Delivery) error {
	log := logger.FromContext(mc.ctx)

	// Unmarshal event
	event, err := UnmarshalEvent(delivery.Body())
	if err != nil {
		return fmt.Errorf("unmarshal event: %w", err)
	}

	log.Infof("Received permission update event: type=%s, timestamp=%s",
		event.Type, event.Timestamp.Format("2006-01-02 15:04:05"))

	// Send to updater
	if err := mc.updater.SendEvent(event); err != nil {
		return fmt.Errorf("send event to updater: %w", err)
	}

	return nil
}

// MQProducer publishes permission update events to message queue
type MQProducer struct {
	producer Producer
	config   MQProducerConfig
}

// MQProducerConfig configures the MQ producer
type MQProducerConfig struct {
	ExchangeName string // Exchange name
	RoutingKey   string // Routing key
	Mandatory    bool   // Mandatory flag
	Immediate    bool   // Immediate flag
}

// DefaultMQProducerConfig returns default MQ producer configuration
func DefaultMQProducerConfig() MQProducerConfig {
	return MQProducerConfig{
		ExchangeName: "casbin.exchange",
		RoutingKey:   "casbin.update",
		Mandatory:    false,
		Immediate:    false,
	}
}

// NewMQProducer creates a new MQ producer for permission updates
func NewMQProducer(producer Producer, config MQProducerConfig) *MQProducer {
	return &MQProducer{
		producer: producer,
		config:   config,
	}
}

// PublishRolePolicyUpdate publishes a role policy update event
func (mp *MQProducer) PublishRolePolicyUpdate(roleID int, roleName string) error {
	event := &UpdateEvent{
		Type: UpdateTypeRolePolicy,
		Data: map[string]interface{}{
			"role_id":   roleID,
			"role_name": roleName,
		},
	}
	return mp.publishEvent(event)
}

// PublishUserRoleUpdate publishes a user role update event
func (mp *MQProducer) PublishUserRoleUpdate(userID int, username string) error {
	event := &UpdateEvent{
		Type: UpdateTypeUserRole,
		Data: map[string]interface{}{
			"user_id":  userID,
			"username": username,
		},
	}
	return mp.publishEvent(event)
}

// PublishDeleteRole publishes a delete role event
func (mp *MQProducer) PublishDeleteRole(roleName string) error {
	event := &UpdateEvent{
		Type: UpdateTypeDeleteRole,
		Data: map[string]interface{}{
			"role_name": roleName,
		},
	}
	return mp.publishEvent(event)
}

// PublishDeleteUser publishes a delete user event
func (mp *MQProducer) PublishDeleteUser(username string) error {
	event := &UpdateEvent{
		Type: UpdateTypeDeleteUser,
		Data: map[string]interface{}{
			"username": username,
		},
	}
	return mp.publishEvent(event)
}

// PublishFullSync publishes a full sync event
func (mp *MQProducer) PublishFullSync() error {
	event := &UpdateEvent{
		Type: UpdateTypeFullSync,
		Data: map[string]interface{}{},
	}
	return mp.publishEvent(event)
}

// publishEvent publishes an event to MQ
func (mp *MQProducer) publishEvent(event *UpdateEvent) error {
	body, err := MarshalEvent(event)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}

	headers := map[string]interface{}{
		"event_type": string(event.Type),
		"timestamp":  event.Timestamp.Unix(),
	}

	return mp.producer.Publish(
		mp.config.ExchangeName,
		mp.config.RoutingKey,
		mp.config.Mandatory,
		mp.config.Immediate,
		body,
		headers,
	)
}

// Helper function to create event from JSON string (for testing)
func CreateEventFromJSON(jsonStr string) (*UpdateEvent, error) {
	var event UpdateEvent
	if err := json.Unmarshal([]byte(jsonStr), &event); err != nil {
		return nil, err
	}
	return &event, nil
}
