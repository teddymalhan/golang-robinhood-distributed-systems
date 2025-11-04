package gateway

import (
	"fmt"
	"sync"

	"go-robinhood-distributed-systems/models"
	"go-robinhood-distributed-systems/services/publisher"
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
func (g *Gateway) RouteOrder(order *models.Order) (string, string, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

	if len(g.publishers) == 0 {
		return "", "", fmt.Errorf("no publishers available")
	}

	// Simple round-robin routing
	selectedPublisher := g.publishers[g.nextIndex%len(g.publishers)]
	g.nextIndex++

	exchangeOrderID, err := selectedPublisher.PublishOrder(order)
	if err != nil {
		return "", "", err
	}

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

