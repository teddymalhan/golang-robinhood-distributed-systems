package kafka

import (
	"context"
	"sync"

	"go-robinhood-distributed-systems/models"
	"go-robinhood-distributed-systems/tracing"
	"go.opentelemetry.io/otel/attribute"
)

// EventWithContext wraps an event with trace context
type EventWithContext struct {
	Event   *models.OrderEvent
	TraceID string
	SpanID  string
}

// CDC is a mock Kafka CDC implementation using channels
type CDC struct {
	mu     sync.RWMutex
	events chan *EventWithContext
	subs   []chan *EventWithContext
}

// NewCDC creates a new CDC instance
func NewCDC() *CDC {
	cdc := &CDC{
		events: make(chan *EventWithContext, 1000),
		subs:   make([]chan *EventWithContext, 0),
	}
	go cdc.broadcast()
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
	)

	// Extract trace context
	spanContext := span.SpanContext()
	traceID := spanContext.TraceID().String()
	spanID := spanContext.SpanID().String()

	eventWithContext := &EventWithContext{
		Event:   event,
		TraceID: traceID,
		SpanID:  spanID,
	}

	cdc.events <- eventWithContext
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

// broadcast broadcasts events to all subscribers
func (cdc *CDC) broadcast() {
	for eventWithContext := range cdc.events {
		cdc.mu.RLock()
		subs := make([]chan *EventWithContext, len(cdc.subs))
		copy(subs, cdc.subs)
		cdc.mu.RUnlock()

		for _, sub := range subs {
			select {
			case sub <- eventWithContext:
			default:
				// Channel full, skip
			}
		}
	}
}

