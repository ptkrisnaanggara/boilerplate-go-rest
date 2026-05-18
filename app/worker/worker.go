package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Handler processes a message. Return nil to ACK, error to NACK/requeue.
type Handler func(ctx context.Context, msg Message) error

// Message represents a consumed message
type Message struct {
	Type            string          `json:"type"`
	Data            json.RawMessage `json:"data"`
	UniqId          string          `json:"uniqId,omitempty"`
	ExecuteDateTime string          `json:"executeDateTime,omitempty"`
	DeliveryTag     uint64          `json:"-"`
	Attempt         int             `json:"-"`
}

// WorkerConfig holds worker configuration
type WorkerConfig struct {
	AMQPURL         string
	QueueName       string
	RetryQueue      string        // Queue for retries (empty = no retry)
	DeadLetterQueue string        // Queue for failed messages after max retries
	Concurrency     int           // Number of concurrent consumers
	MaxRetries      int           // Max retry attempts before dead-lettering
	PrefetchCount   int           // How many messages to prefetch
	ReconnectDelay  time.Duration // Delay between reconnection attempts
}

// DefaultWorkerConfig returns sensible defaults
func DefaultWorkerConfig(queueName string) WorkerConfig {
	return WorkerConfig{
		AMQPURL:         os.Getenv("AMQP_URL"),
		QueueName:       queueName,
		RetryQueue:      queueName + ".retry",
		DeadLetterQueue: queueName + ".dlq",
		Concurrency:     3,
		MaxRetries:      3,
		PrefetchCount:   10,
		ReconnectDelay:  5 * time.Second,
	}
}

// Worker consumes messages from RabbitMQ
type Worker struct {
	cfg      WorkerConfig
	handler  Handler
	conn     *amqp.Connection
	channel  *amqp.Channel
	done     chan struct{}
	wg       sync.WaitGroup
}

// NewWorker creates a new worker
func NewWorker(cfg WorkerConfig, handler Handler) *Worker {
	return &Worker{
		cfg:     cfg,
		handler: handler,
		done:    make(chan struct{}),
	}
}

// Start begins consuming messages (blocking)
func (w *Worker) Start(ctx context.Context) error {
	if err := w.connect(); err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}

	if err := w.setupQueues(); err != nil {
		return fmt.Errorf("failed to setup queues: %w", err)
	}

	if err := w.channel.Qos(w.cfg.PrefetchCount, 0, false); err != nil {
		return fmt.Errorf("failed to set QoS: %w", err)
	}

	msgs, err := w.channel.Consume(
		w.cfg.QueueName,
		"",    // consumer tag (auto-generated)
		false, // auto-ack (manual for reliability)
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to start consuming: %w", err)
	}

	slog.Info("Worker started",
		slog.String("queue", w.cfg.QueueName),
		slog.Int("concurrency", w.cfg.Concurrency),
	)

	// Handle graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Start consumer goroutines
	for i := 0; i < w.cfg.Concurrency; i++ {
		w.wg.Add(1)
		go w.consume(ctx, msgs, i)
	}

	select {
	case <-ctx.Done():
		slog.Info("Worker context cancelled, shutting down...")
	case <-quit:
		slog.Info("Worker received shutdown signal...")
	}

	close(w.done)
	w.wg.Wait()
	w.close()

	slog.Info("Worker stopped gracefully")
	return nil
}

func (w *Worker) consume(ctx context.Context, msgs <-chan amqp.Delivery, workerID int) {
	defer w.wg.Done()

	for {
		select {
		case <-w.done:
			return
		case delivery, ok := <-msgs:
			if !ok {
				return
			}
			w.processMessage(ctx, delivery, workerID)
		}
	}
}

func (w *Worker) processMessage(ctx context.Context, delivery amqp.Delivery, workerID int) {
	var msg Message
	if err := json.Unmarshal(delivery.Body, &msg); err != nil {
		slog.Error("Failed to unmarshal message",
			slog.Int("worker", workerID),
			slog.String("error", err.Error()),
		)
		// Invalid message, send to DLQ
		delivery.Nack(false, false)
		return
	}

	msg.DeliveryTag = delivery.DeliveryTag

	// Get retry count from headers
	attempt := 0
	if delivery.Headers != nil {
		if retryCount, ok := delivery.Headers["x-retry-count"].(int32); ok {
			attempt = int(retryCount)
		}
	}
	msg.Attempt = attempt

	slog.Debug("Processing message",
		slog.Int("worker", workerID),
		slog.String("type", msg.Type),
		slog.String("uniq_id", msg.UniqId),
		slog.Int("attempt", attempt),
	)

	// Process with timeout
	processCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	if err := w.handler(processCtx, msg); err != nil {
		slog.Error("Message processing failed",
			slog.Int("worker", workerID),
			slog.String("type", msg.Type),
			slog.String("uniq_id", msg.UniqId),
			slog.Int("attempt", attempt),
			slog.String("error", err.Error()),
		)

		// Retry or dead-letter
		if attempt < w.cfg.MaxRetries && w.cfg.RetryQueue != "" {
			w.publishRetry(delivery.Body, attempt+1)
			delivery.Ack(false)
		} else {
			// Max retries exceeded, send to DLQ
			if w.cfg.DeadLetterQueue != "" {
				w.publishDLQ(delivery.Body, err.Error(), attempt)
			}
			delivery.Nack(false, false)
		}
		return
	}

	delivery.Ack(false)
	slog.Debug("Message processed successfully",
		slog.Int("worker", workerID),
		slog.String("type", msg.Type),
		slog.String("uniq_id", msg.UniqId),
	)
}

func (w *Worker) publishRetry(body []byte, retryCount int) {
	if w.channel == nil {
		return
	}

	headers := amqp.Table{
		"x-retry-count": int32(retryCount),
	}

	err := w.channel.Publish("", w.cfg.RetryQueue, false, false, amqp.Publishing{
		DeliveryMode: amqp.Persistent,
		ContentType:  "application/json",
		Body:         body,
		Headers:      headers,
		Expiration:   fmt.Sprintf("%d", retryCount*5000), // Exponential backoff via TTL
	})
	if err != nil {
		slog.Error("Failed to publish to retry queue", slog.String("error", err.Error()))
	}
}

func (w *Worker) publishDLQ(body []byte, errMsg string, attempt int) {
	if w.channel == nil {
		return
	}

	headers := amqp.Table{
		"x-retry-count": int32(attempt),
		"x-error":       errMsg,
		"x-failed-at":   time.Now().Format(time.RFC3339),
	}

	err := w.channel.Publish("", w.cfg.DeadLetterQueue, false, false, amqp.Publishing{
		DeliveryMode: amqp.Persistent,
		ContentType:  "application/json",
		Body:         body,
		Headers:      headers,
	})
	if err != nil {
		slog.Error("Failed to publish to DLQ", slog.String("error", err.Error()))
	}
}

func (w *Worker) connect() error {
	heartbeat := os.Getenv("AMQP_HEARTBEAT")
	if heartbeat == "" {
		heartbeat = "60"
	}

	connURL := fmt.Sprintf("%s?heartbeat=%s", w.cfg.AMQPURL, heartbeat)

	conn, err := amqp.Dial(connURL)
	if err != nil {
		return err
	}
	w.conn = conn

	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	w.channel = ch

	return nil
}

func (w *Worker) setupQueues() error {
	// Main queue
	_, err := w.channel.QueueDeclare(w.cfg.QueueName, true, false, false, false, nil)
	if err != nil {
		return err
	}

	// Retry queue (messages expire and go back to main queue)
	if w.cfg.RetryQueue != "" {
		args := amqp.Table{
			"x-dead-letter-exchange":    "",
			"x-dead-letter-routing-key": w.cfg.QueueName,
		}
		_, err = w.channel.QueueDeclare(w.cfg.RetryQueue, true, false, false, false, args)
		if err != nil {
			return err
		}
	}

	// Dead letter queue
	if w.cfg.DeadLetterQueue != "" {
		_, err = w.channel.QueueDeclare(w.cfg.DeadLetterQueue, true, false, false, false, nil)
		if err != nil {
			return err
		}
	}

	return nil
}

func (w *Worker) close() {
	if w.channel != nil {
		w.channel.Close()
	}
	if w.conn != nil {
		w.conn.Close()
	}
}
