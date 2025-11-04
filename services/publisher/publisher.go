package publisher

import (
	"fmt"
	"sync"

	"go-robinhood-distributed-systems/models"
	"go-robinhood-distributed-systems/services/exchange"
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
func (p *Publisher) PublishOrder(order *models.Order) (string, error) {
	exchangeOrderID, err := p.Exchange.SubmitOrder(order)
	if err != nil {
		return "", fmt.Errorf("failed to submit order to exchange %s: %w", p.Exchange.GetName(), err)
	}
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

