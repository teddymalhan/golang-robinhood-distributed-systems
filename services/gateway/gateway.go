package gateway

import (
	"context"
	"fmt"
	"sync"

	"go-robinhood-distributed-systems/models"
	"go-robinhood-distributed-systems/services/publisher"
	"go-robinhood-distributed-systems/tracing"
	"go.opentelemetry.io/otel/attribute"
)

// Gateway routes orders to appropriate publishers
type Gateway struct {
	mu         sync.RWMutex
	publishers []*publisher.Publisher
	nextIndex  int
}

// NewGateway creates a new gateway
func NewGateway() *Gateway {
	return &Gateway{
		publishers: make([]*publisher.Publisher, 0),
	}
}

// AddPublisher adds a publisher to the gateway
func (g *Gateway) AddPublisher(pub *publisher.Publisher) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.publishers = append(g.publishers, pub)
}

// RouteOrder routes an order to an appropriate publisher
func (g *Gateway) RouteOrder(ctx context.Context, order *models.Order) (string, string, error) {
	ctx, span := tracing.StartSpan(ctx, "gateway.RouteOrder")
	defer span.End()

	span.SetAttributes(
		attribute.String("order_id", order.OrderID),
		attribute.String("user_id", order.UserID),
		attribute.String("symbol", order.Symbol),
	)

	g.mu.RLock()
	publisherCount := len(g.publishers)
	g.mu.RUnlock()

	if publisherCount == 0 {
		err := fmt.Errorf("no publishers available")
		span.RecordError(err)
		return "", "", err
	}

	g.mu.Lock()
	// Simple round-robin routing
	selectedPublisher := g.publishers[g.nextIndex%publisherCount]
	g.nextIndex++
	g.mu.Unlock()

	span.SetAttributes(
		attribute.String("publisher_id", selectedPublisher.GetID()),
		attribute.String("exchange_name", selectedPublisher.GetExchangeName()),
	)

	exchangeOrderID, err := selectedPublisher.PublishOrder(ctx, order)
	if err != nil {
		span.RecordError(err)
		return "", "", err
	}

	span.SetAttributes(attribute.String("exchange_order_id", exchangeOrderID))

	return exchangeOrderID, selectedPublisher.GetID(), nil
}

// GetPublishers returns all publishers
func (g *Gateway) GetPublishers() []*publisher.Publisher {
	g.mu.RLock()
	defer g.mu.RUnlock()

	publishers := make([]*publisher.Publisher, len(g.publishers))
	copy(publishers, g.publishers)
	return publishers
}

