package publisher

import (
	"context"
	"fmt"
	"sync"

	"go-robinhood-distributed-systems/models"
	"go-robinhood-distributed-systems/services/exchange"
	"go-robinhood-distributed-systems/tracing"
	"go.opentelemetry.io/otel/attribute"
)

// Publisher represents a publisher that connects to an exchange
type Publisher struct {
	ID       string
	Exchange exchange.Exchange
	mu       sync.RWMutex
}

// NewPublisher creates a new publisher
func NewPublisher(id string, exchange exchange.Exchange) *Publisher {
	return &Publisher{
		ID:       id,
		Exchange: exchange,
	}
}

// PublishOrder publishes an order to the exchange
func (p *Publisher) PublishOrder(ctx context.Context, order *models.Order) (string, error) {
	ctx, span := tracing.StartSpan(ctx, "publisher.PublishOrder")
	defer span.End()

	span.SetAttributes(
		attribute.String("publisher_id", p.ID),
		attribute.String("exchange_name", p.Exchange.GetName()),
		attribute.String("order_id", order.OrderID),
		attribute.String("symbol", order.Symbol),
	)

	exchangeOrderID, err := p.Exchange.SubmitOrder(ctx, order)
	if err != nil {
		span.RecordError(err)
		return "", fmt.Errorf("failed to submit order to exchange %s: %w", p.Exchange.GetName(), err)
	}

	span.SetAttributes(attribute.String("exchange_order_id", exchangeOrderID))

	return exchangeOrderID, nil
}

// GetID returns the publisher ID
func (p *Publisher) GetID() string {
	return p.ID
}

// GetExchangeName returns the exchange name
func (p *Publisher) GetExchangeName() string {
	return p.Exchange.GetName()
}

