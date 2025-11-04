package stream

import (
	"context"
	"log"
	"time"

	"go-robinhood-distributed-systems/db"
	"go-robinhood-distributed-systems/kafka"
	"go-robinhood-distributed-systems/models"
	"go-robinhood-distributed-systems/tracing"
	"go.opentelemetry.io/otel/attribute"
)

// Consumer processes Kafka CDC events
type Consumer struct {
	cdc       *kafka.CDC
	positionsDB *db.PositionsDB
	stop      chan struct{}
}

// NewConsumer creates a new stream consumer
func NewConsumer(cdc *kafka.CDC, positionsDB *db.PositionsDB) *Consumer {
	return &Consumer{
		cdc:        cdc,
		positionsDB: positionsDB,
		stop:       make(chan struct{}),
	}
}

// Start starts consuming events
func (c *Consumer) Start() {
	events := c.cdc.Subscribe()
	go func() {
		for {
			select {
			case eventWithContext := <-events:
				c.processEvent(context.Background(), eventWithContext)
			case <-c.stop:
				return
			}
		}
	}()
}

// Stop stops the consumer
func (c *Consumer) Stop() {
	close(c.stop)
}

// processEvent processes an order event
func (c *Consumer) processEvent(ctx context.Context, eventWithContext *kafka.EventWithContext) {
	event := eventWithContext.Event

	// Create a new span linked to the trace from the event
	// If trace ID is available, try to link to it
	ctx, span := tracing.StartSpan(ctx, "stream_consumer.processEvent")
	defer span.End()

	span.SetAttributes(
		attribute.String("event_type", event.EventType),
		attribute.String("order_id", event.OrderID),
		attribute.String("user_id", event.UserID),
		attribute.String("symbol", event.Symbol),
	)

	if eventWithContext.TraceID != "" {
		span.SetAttributes(attribute.String("parent_trace_id", eventWithContext.TraceID))
	}

	log.Printf("Processing event: %s for order %s", event.EventType, event.OrderID)

	switch event.EventType {
	case "ORDER_FILLED":
		_, updateSpan := tracing.StartSpan(ctx, "stream_consumer.updatePosition")
		// Update position when order is filled
		position := &models.Position{
			UserID:      event.UserID,
			Symbol:      event.Symbol,
			Quantity:    event.Quantity,
			AveragePrice: event.Price,
			RealizedPL:  0,
			UpdatedAt:   time.Now(),
		}

		// Get existing position
		existing, err := c.positionsDB.GetPosition(event.UserID, event.Symbol)
		if err != nil {
			updateSpan.RecordError(err)
			updateSpan.End()
			log.Printf("Error getting existing position: %v", err)
			return
		}

		// Update position
		position.Quantity = existing.Quantity + event.Quantity
		if position.Quantity != 0 {
			// Calculate new average price
			totalCost := existing.AveragePrice*float64(existing.Quantity) + event.Price*float64(event.Quantity)
			position.AveragePrice = totalCost / float64(position.Quantity)
		}

		updateSpan.SetAttributes(
			attribute.Int("quantity", position.Quantity),
			attribute.Float64("average_price", position.AveragePrice),
		)

		if err := c.positionsDB.UpdatePosition(position); err != nil {
			updateSpan.RecordError(err)
			updateSpan.End()
			log.Printf("Error updating position: %v", err)
			return
		}

		updateSpan.End()

		log.Printf("Updated position for user %s: %s %d shares at $%.2f",
			event.UserID, event.Symbol, position.Quantity, position.AveragePrice)

	case "ORDER_SUBMITTED", "ORDER_CREATED":
		// Log events but don't update positions yet
		log.Printf("Order %s status: %s", event.OrderID, event.Status)

	default:
		log.Printf("Unknown event type: %s", event.EventType)
	}
}

