package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/segmentio/kafka-go"
	"go-robinhood-distributed-systems/models"
	"go-robinhood-distributed-systems/tracing"
	"go.opentelemetry.io/otel/attribute"
)

const (
	defaultTopic         = "order-events"
	defaultBrokerAddress = "localhost:9092"
)

// EventWithContext wraps an event with trace context
type EventWithContext struct {
	Event   *models.OrderEvent
	TraceID string
	SpanID  string
}

// CDC is a Kafka CDC implementation using Kafka
type CDC struct {
	mu          sync.RWMutex
	writer      *kafka.Writer
	reader      *kafka.Reader
	subs        []chan *EventWithContext
	topic       string
	brokerAddrs []string
}

// NewCDC creates a new CDC instance
func NewCDC() *CDC {
	topic := os.Getenv("KAFKA_TOPIC")
	if topic == "" {
		topic = defaultTopic
	}

	brokerAddr := os.Getenv("KAFKA_BROKER")
	if brokerAddr == "" {
		brokerAddr = defaultBrokerAddress
	}

	cdc := &CDC{
		topic:       topic,
		brokerAddrs: []string{brokerAddr},
		subs:        make([]chan *EventWithContext, 0),
	}

	// Create Kafka writer for publishing
	cdc.writer = &kafka.Writer{
		Addr:         kafka.TCP(brokerAddr),
		Topic:        topic,
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireOne,
		Async:        false,
		BatchTimeout: 10 * time.Millisecond,
		BatchSize:    1,
	}

	// Create Kafka reader for consuming
	cdc.reader = kafka.NewReader(kafka.ReaderConfig{
		Brokers:        []string{brokerAddr},
		Topic:          topic,
		GroupID:        "robinhood-cdc-consumer",
		StartOffset:    kafka.LastOffset,
		MinBytes:       10e3, // 10KB
		MaxBytes:       10e6, // 10MB
		CommitInterval: time.Second,
	})

	// Start consuming messages
	go cdc.consume()

	return cdc
}

// Publish publishes an event to Kafka with trace context
func (cdc *CDC) Publish(ctx context.Context, event *models.OrderEvent) error {
	ctx, span := tracing.StartSpan(ctx, "kafka.Publish")
	defer span.End()

	span.SetAttributes(
		attribute.String("event_type", event.EventType),
		attribute.String("order_id", event.OrderID),
		attribute.String("user_id", event.UserID),
		attribute.String("kafka_topic", cdc.topic),
	)

	// Extract trace context
	spanContext := span.SpanContext()
	traceID := spanContext.TraceID().String()
	spanID := spanContext.SpanID().String()

	// Create event with context
	eventWithContext := &EventWithContext{
		Event:   event,
		TraceID: traceID,
		SpanID:  spanID,
	}

	// Serialize event
	eventJSON, err := json.Marshal(eventWithContext)
	if err != nil {
		span.RecordError(err)
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	// Create Kafka message
	message := kafka.Message{
		Key:   []byte(event.OrderID),
		Value: eventJSON,
		Headers: []kafka.Header{
			{Key: "trace_id", Value: []byte(traceID)},
			{Key: "span_id", Value: []byte(spanID)},
		},
		Time: time.Now(),
	}

	// Write to Kafka
	if err := cdc.writer.WriteMessages(ctx, message); err != nil {
		span.RecordError(err)
		return fmt.Errorf("failed to write message to Kafka: %w", err)
	}

	span.SetAttributes(attribute.String("kafka_message_key", event.OrderID))
	return nil
}

// Subscribe creates a subscription channel for events
func (cdc *CDC) Subscribe() <-chan *EventWithContext {
	cdc.mu.Lock()
	defer cdc.mu.Unlock()

	ch := make(chan *EventWithContext, 100)
	cdc.subs = append(cdc.subs, ch)
	return ch
}

// consume consumes messages from Kafka and broadcasts to subscribers
func (cdc *CDC) consume() {
	for {
		ctx := context.Background()
		msg, err := cdc.reader.ReadMessage(ctx)
		if err != nil {
			log.Printf("Error reading message from Kafka: %v", err)
			time.Sleep(time.Second)
			continue
		}

		// Deserialize event
		var eventWithContext EventWithContext
		if err := json.Unmarshal(msg.Value, &eventWithContext); err != nil {
			log.Printf("Error unmarshaling event: %v", err)
			continue
		}

		// Extract trace context from headers if available
		for _, header := range msg.Headers {
			if header.Key == "trace_id" {
				eventWithContext.TraceID = string(header.Value)
			}
			if header.Key == "span_id" {
				eventWithContext.SpanID = string(header.Value)
			}
		}

		// Broadcast to all subscribers
		cdc.mu.RLock()
		subs := make([]chan *EventWithContext, len(cdc.subs))
		copy(subs, cdc.subs)
		cdc.mu.RUnlock()

		for _, sub := range subs {
			select {
			case sub <- &eventWithContext:
			default:
				// Channel full, skip
				log.Printf("Subscriber channel full, skipping event %s", eventWithContext.Event.OrderID)
			}
		}

		// Commit message
		if err := cdc.reader.CommitMessages(ctx, msg); err != nil {
			log.Printf("Error committing message: %v", err)
		}
	}
}

// Close closes the CDC connections
func (cdc *CDC) Close() error {
	var errs []error
	if err := cdc.writer.Close(); err != nil {
		errs = append(errs, fmt.Errorf("failed to close writer: %w", err))
	}
	if err := cdc.reader.Close(); err != nil {
		errs = append(errs, fmt.Errorf("failed to close reader: %w", err))
	}
	if len(errs) > 0 {
		return fmt.Errorf("errors closing CDC: %v", errs)
	}
	return nil
}

