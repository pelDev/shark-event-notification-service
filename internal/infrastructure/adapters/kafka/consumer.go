package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	config "github.com/commitshark/notification-svc/internal"
	"github.com/commitshark/notification-svc/internal/domain/events"
	"github.com/segmentio/kafka-go"
)

const COMMIT_BATCH_SIZE = 2

const (
	healthCheckInterval       = 10 * time.Second
	healthCheckTimeout        = 5 * time.Second
	maxFailedHealthChecks     = 3
	maxConsecutiveFetchErrors = 10
)

type KafkaConsumer struct {
	reader        *kafka.Reader
	handler       *KafkaMessageHandler
	topic         string
	consumerGroup string
	brokers       []string
	logger        *log.Logger
}

func NewKafkaConsumer(
	kConfig config.KafkaConfig,
	handler *KafkaMessageHandler,
) *KafkaConsumer {
	logger := log.New(os.Stdout, "[KafkaConsumer] ", log.LstdFlags)

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  kConfig.Brokers,
		Topic:    kConfig.Topic,
		GroupID:  kConfig.ConsumerGroup,
		MinBytes: 10e3, // 10KB
		MaxBytes: 10e6, // 10MB
		// Disable auto commit
		CommitInterval: 0,
		ErrorLogger:    kafka.LoggerFunc(logger.Printf),
	})

	return &KafkaConsumer{
		reader:        reader,
		handler:       handler,
		topic:         kConfig.Topic,
		consumerGroup: kConfig.ConsumerGroup,
		brokers:       kConfig.Brokers,
		logger:        logger,
	}
}

// Start consumes messages until ctx is cancelled (returns nil) or the consumer
// hits an unrecoverable condition (returns a non-nil error) such as the brokers
// being unreachable for too long or the reader being closed. Callers should
// treat a non-nil error as fatal so the process can be restarted.
func (c *KafkaConsumer) Start(ctx context.Context) error {
	c.logger.Printf("Starting Kafka consumer for topic: %s", c.topic)
	defer c.reader.Close()

	runCtx, stop := context.WithCancelCause(ctx)
	defer stop(nil)

	// kafka-go retries broker failures internally and FetchMessage just blocks,
	// so actively probe the brokers to detect an outage.
	go c.monitorBrokers(runCtx, stop)

	var toCommit []kafka.Message
	consecutiveErrors := 0

	for {
		msg, err := c.reader.FetchMessage(runCtx)
		if err != nil {
			if ctx.Err() != nil {
				c.logger.Println("Context cancelled, stopping consumer")
				return nil
			}
			if cause := context.Cause(runCtx); cause != nil {
				return cause
			}
			if errors.Is(err, io.EOF) {
				return fmt.Errorf("kafka reader closed unexpectedly: %w", err)
			}

			consecutiveErrors++
			c.logger.Printf("Error fetching message (%d/%d): %v", consecutiveErrors, maxConsecutiveFetchErrors, err)
			if consecutiveErrors >= maxConsecutiveFetchErrors {
				return fmt.Errorf("kafka fetch failed %d times in a row: %w", consecutiveErrors, err)
			}

			select {
			case <-runCtx.Done():
			case <-time.After(time.Second):
			}
			continue
		}
		consecutiveErrors = 0

		// Process message
		if err := c.processMessage(runCtx, msg); err != nil {
			c.logger.Printf("Failed to process message: %v", err)
			// TODO: send to DLQ
			continue
		}

		// Batch Commit offset
		toCommit = append(toCommit, msg)

		if len(toCommit) >= COMMIT_BATCH_SIZE {
			if err := c.reader.CommitMessages(runCtx, toCommit...); err != nil {
				c.logger.Printf("Failed to commit message: %v", err)
			} else {
				c.logger.Printf("%v message(s) committed to kafka", len(toCommit))
			}
			toCommit = nil
		}
	}
}

// monitorBrokers periodically dials the configured brokers and cancels the
// consumer with an error once none of them are reachable for
// maxFailedHealthChecks consecutive checks.
func (c *KafkaConsumer) monitorBrokers(ctx context.Context, stop context.CancelCauseFunc) {
	ticker := time.NewTicker(healthCheckInterval)
	defer ticker.Stop()

	failures := 0
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}

		err := c.pingBrokers(ctx)
		if err == nil {
			if failures > 0 {
				c.logger.Println("Kafka brokers reachable again")
			}
			failures = 0
			continue
		}
		if ctx.Err() != nil {
			return
		}

		failures++
		c.logger.Printf("Kafka health check failed (%d/%d): %v", failures, maxFailedHealthChecks, err)
		if failures >= maxFailedHealthChecks {
			stop(fmt.Errorf("kafka brokers unreachable after %d health checks: %w", failures, err))
			return
		}
	}
}

func (c *KafkaConsumer) pingBrokers(ctx context.Context) error {
	var lastErr error
	for _, broker := range c.brokers {
		dialCtx, cancel := context.WithTimeout(ctx, healthCheckTimeout)
		conn, err := kafka.DialContext(dialCtx, "tcp", broker)
		if err == nil {
			_, err = conn.Brokers()
			conn.Close()
		}
		cancel()
		if err == nil {
			return nil
		}
		lastErr = err
	}
	return lastErr
}

func (c *KafkaConsumer) processMessage(ctx context.Context, msg kafka.Message) error {
	var request events.DomainEvent

	if err := json.Unmarshal(msg.Value, &request); err != nil {
		return fmt.Errorf("failed to unmarshal message: %w", err)
	}

	c.logger.Printf("Processing event: %s ---> Type %s", request.ID, request.EventType)

	// Validate
	if err := request.Validate(); err != nil {
		return fmt.Errorf("failed to validate request: %w", err)
	}

	return c.handler.HandleMessage(ctx, request)
}

func (c *KafkaConsumer) Close() error {
	c.logger.Println("Closing Kafka consumer")
	return c.reader.Close()
}
