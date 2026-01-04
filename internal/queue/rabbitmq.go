package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/Nidhi233/taskflow/internal/config"
	"github.com/Nidhi233/taskflow/internal/models"
	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQ struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	config  *config.Config
}

// Connect establishes connection to RabbitMQ
func Connect(cfg *config.Config) (*RabbitMQ, error) {
	conn, err := amqp.Dial(cfg.RabbitMQURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to open channel: %w", err)
	}

	log.Println("✅ Connected to RabbitMQ")

	rmq := &RabbitMQ{
		conn:    conn,
		channel: ch,
		config:  cfg,
	}

	// Setup queues and exchanges
	if err := rmq.setupQueues(); err != nil {
		rmq.Close()
		return nil, err
	}

	return rmq, nil
}

// setupQueues declares queues and exchanges
func (r *RabbitMQ) setupQueues() error {
	// Declare main exchange
	err := r.channel.ExchangeDeclare(
		r.config.ExchangeName,
		"direct",
		true,  // durable
		false, // auto-deleted
		false, // internal
		false, // no-wait
		nil,   // arguments
	)
	if err != nil {
		return fmt.Errorf("failed to declare exchange: %w", err)
	}

	// Declare priority queues (high, medium, low)
	priorities := []struct {
		name     string
		priority int
	}{
		{r.config.QueueName + ".high", 10},
		{r.config.QueueName + ".medium", 5},
		{r.config.QueueName + ".low", 1},
		{r.config.QueueName, 5}, // Default queue
	}

	for _, pq := range priorities {
		args := amqp.Table{
			"x-max-priority": int32(10),
		}
		_, err = r.channel.QueueDeclare(
			pq.name,
			true,  // durable
			false, // delete when unused
			false, // exclusive
			false, // no-wait
			args,  // arguments
		)
		if err != nil {
			return fmt.Errorf("failed to declare queue %s: %w", pq.name, err)
		}

		// Bind to exchange
		err = r.channel.QueueBind(
			pq.name,
			"task",
			r.config.ExchangeName,
			false,
			nil,
		)
		if err != nil {
			return fmt.Errorf("failed to bind queue %s: %w", pq.name, err)
		}
	}

	// Declare dead-letter queue
	_, err = r.channel.QueueDeclare(
		r.config.DLQName,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to declare DLQ: %w", err)
	}

	log.Println("✅ RabbitMQ queues configured with priority support")
	return nil
}

// TaskMessage represents a message in the queue
type TaskMessage struct {
	TaskID uint `json:"task_id"`
}

// Publish publishes a task to the appropriate priority queue
func (r *RabbitMQ) Publish(task *models.Task) error {
	msg := TaskMessage{TaskID: task.ID}
	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal task: %w", err)
	}

	// Determine queue based on priority
	queueName := r.getQueueByPriority(task.Priority)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = r.channel.PublishWithContext(
		ctx,
		r.config.ExchangeName,
		"task",
		false, // mandatory
		false, // immediate
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			ContentType:  "application/json",
			Body:         body,
			Timestamp:    time.Now(),
			Priority:     uint8(task.Priority),
		},
	)
	if err != nil {
		return fmt.Errorf("failed to publish task: %w", err)
	}

	log.Printf("📤 Published task ID: %d to %s (priority: %d)", task.ID, queueName, task.Priority)
	return nil
}

// getQueueByPriority returns queue name based on priority
func (r *RabbitMQ) getQueueByPriority(priority int) string {
	if priority >= 8 {
		return r.config.QueueName + ".high"
	} else if priority >= 4 {
		return r.config.QueueName + ".medium"
	}
	return r.config.QueueName + ".low"
}

// PublishToRetryWithDelay publishes a task to retry with specific delay
func (r *RabbitMQ) PublishToRetryWithDelay(task *models.Task, delayMs int64) error {
	// Create a dynamic retry queue with specific TTL
	retryQueueName := fmt.Sprintf("%s.retry.%dms", r.config.RetryQueue, delayMs)

	retryArgs := amqp.Table{
		"x-message-ttl":             delayMs,
		"x-dead-letter-exchange":    r.config.ExchangeName,
		"x-dead-letter-routing-key": "task",
	}

	// Declare dynamic retry queue
	_, err := r.channel.QueueDeclare(
		retryQueueName,
		true,
		false,
		false,
		false,
		retryArgs,
	)
	if err != nil {
		return fmt.Errorf("failed to declare retry queue: %w", err)
	}

	msg := TaskMessage{TaskID: task.ID}
	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal task: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = r.channel.PublishWithContext(
		ctx,
		"",
		retryQueueName,
		false,
		false,
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			ContentType:  "application/json",
			Body:         body,
			Timestamp:    time.Now(),
		},
	)
	if err != nil {
		return fmt.Errorf("failed to publish to retry queue: %w", err)
	}

	log.Printf("🔄 Published task ID: %d to retry queue (delay: %dms, attempt: %d)",
		task.ID, delayMs, task.RetryCount)
	return nil
}

// PublishToDLQ publishes a task to dead-letter queue
func (r *RabbitMQ) PublishToDLQ(task *models.Task) error {
	msg := TaskMessage{TaskID: task.ID}
	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal task: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = r.channel.PublishWithContext(
		ctx,
		"",
		r.config.DLQName,
		false,
		false,
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			ContentType:  "application/json",
			Body:         body,
			Timestamp:    time.Now(),
		},
	)
	if err != nil {
		return fmt.Errorf("failed to publish to DLQ: %w", err)
	}

	log.Printf("💀 Published task ID: %d to DLQ", task.ID)
	return nil
}

// Consume starts consuming messages from all priority queues
func (r *RabbitMQ) Consume() (<-chan amqp.Delivery, error) {
	// Set prefetch count (QoS)
	err := r.channel.Qos(
		r.config.PrefetchCount,
		0,
		false,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to set QoS: %w", err)
	}

	// Consume from high priority queue first
	queues := []string{
		r.config.QueueName + ".high",
		r.config.QueueName + ".medium",
		r.config.QueueName + ".low",
		r.config.QueueName,
	}

	// Combine messages from all queues into single channel
	combined := make(chan amqp.Delivery)

	for _, qName := range queues {
		msgs, err := r.channel.Consume(
			qName,
			"",    // consumer tag
			false, // auto-ack (FALSE for manual ack)
			false, // exclusive
			false, // no-local
			false, // no-wait
			nil,   // args
		)
		if err != nil {
			return nil, fmt.Errorf("failed to register consumer for %s: %w", qName, err)
		}

		// Forward messages to combined channel
		go func(source <-chan amqp.Delivery) {
			for msg := range source {
				combined <- msg
			}
		}(msgs)
	}

	log.Println("✅ Started consuming messages from all priority queues")
	return combined, nil
}

// Close closes RabbitMQ connection
func (r *RabbitMQ) Close() error {
	if r.channel != nil {
		r.channel.Close()
	}
	if r.conn != nil {
		return r.conn.Close()
	}
	return nil
}
