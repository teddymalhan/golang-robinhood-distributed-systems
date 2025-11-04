package stream

import (
	"log"
	"time"

	"go-robinhood-distributed-systems/db"
	"go-robinhood-distributed-systems/kafka"
	"go-robinhood-distributed-systems/models"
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
			case event := <-events:
				c.processEvent(event)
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
func (c *Consumer) processEvent(event *models.OrderEvent) {
	log.Printf("Processing event: %s for order %s", event.EventType, event.OrderID)

	switch event.EventType {
	case "ORDER_FILLED":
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

		if err := c.positionsDB.UpdatePosition(position); err != nil {
			log.Printf("Error updating position: %v", err)
			return
		}

		log.Printf("Updated position for user %s: %s %d shares at $%.2f",
			event.UserID, event.Symbol, position.Quantity, position.AveragePrice)

	case "ORDER_SUBMITTED", "ORDER_CREATED":
		// Log events but don't update positions yet
		log.Printf("Order %s status: %s", event.OrderID, event.Status)

	default:
		log.Printf("Unknown event type: %s", event.EventType)
	}
}

