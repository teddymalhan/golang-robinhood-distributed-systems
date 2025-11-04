package pricing

import (
	"fmt"
	"log"
	"math/rand"
	"sync"
	"time"

	"go-robinhood-distributed-systems/models"
)

// Service provides real-time pricing updates
type Service struct {
	mu         sync.RWMutex
	subscribers map[string]map[string]chan *models.PriceUpdate // key: userID, value: map[symbol]channel
	prices     map[string]float64                                // key: symbol
	stop       chan struct{}
}

// NewService creates a new pricing service
func NewService() *Service {
	service := &Service{
		subscribers: make(map[string]map[string]chan *models.PriceUpdate),
		prices:      make(map[string]float64),
		stop:        make(chan struct{}),
	}

	// Initialize some default prices
	service.prices["AAPL"] = 150.00
	service.prices["GOOGL"] = 2800.00
	service.prices["MSFT"] = 350.00
	service.prices["TSLA"] = 800.00

	// Start price simulation
	go service.simulatePriceUpdates()

	return service
}

// Subscribe subscribes a user to price updates for symbols
func (s *Service) Subscribe(userID string, symbols []string) (chan *models.PriceUpdate, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	ch := make(chan *models.PriceUpdate, 100)

	if s.subscribers[userID] == nil {
		s.subscribers[userID] = make(map[string]chan *models.PriceUpdate)
	}

	for _, symbol := range symbols {
		s.subscribers[userID][symbol] = ch
	}

	return ch, nil
}

// Unsubscribe unsubscribes a user from price updates
func (s *Service) Unsubscribe(userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.subscribers, userID)
}

// GetPrice returns the current price for a symbol
func (s *Service) GetPrice(symbol string) (float64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	price, exists := s.prices[symbol]
	if !exists {
		return 0, fmt.Errorf("symbol not found: %s", symbol)
	}
	return price, nil
}

// simulatePriceUpdates simulates real-time price updates
func (s *Service) simulatePriceUpdates() {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.mu.Lock()
			// Update prices with random fluctuations
			for symbol := range s.prices {
				change := (rand.Float64() - 0.5) * 2.0 // -1.0 to 1.0
				s.prices[symbol] += change
				if s.prices[symbol] < 0 {
					s.prices[symbol] = 1.0
				}

				// Notify subscribers
				update := &models.PriceUpdate{
					Symbol:    symbol,
					Price:     s.prices[symbol],
					Timestamp: time.Now(),
				}

				for userID, userSubs := range s.subscribers {
					if ch, exists := userSubs[symbol]; exists {
						select {
						case ch <- update:
						default:
							log.Printf("Channel full for user %s, symbol %s", userID, symbol)
						}
					}
				}
			}
			s.mu.Unlock()
		case <-s.stop:
			return
		}
	}
}

// Stop stops the pricing service
func (s *Service) Stop() {
	close(s.stop)
}

