package kafka

import (
	"sync"

	"go-robinhood-distributed-systems/models"
)

// CDC is a mock Kafka CDC implementation using channels
type CDC struct {
	mu     sync.RWMutex
	events chan *models.OrderEvent
	subs   []chan *models.OrderEvent
}

// NewCDC creates a new CDC instance
func NewCDC() *CDC {
	cdc := &CDC{
		events: make(chan *models.OrderEvent, 1000),
		subs:   make([]chan *models.OrderEvent, 0),
	}
	go cdc.broadcast()
	return cdc
}

// Publish publishes an event to Kafka
func (cdc *CDC) Publish(event *models.OrderEvent) error {
	cdc.events <- event
	return nil
}

// Subscribe creates a subscription channel for events
func (cdc *CDC) Subscribe() <-chan *models.OrderEvent {
	cdc.mu.Lock()
	defer cdc.mu.Unlock()

	ch := make(chan *models.OrderEvent, 100)
	cdc.subs = append(cdc.subs, ch)
	return ch
}

// broadcast broadcasts events to all subscribers
func (cdc *CDC) broadcast() {
	for event := range cdc.events {
		cdc.mu.RLock()
		subs := make([]chan *models.OrderEvent, len(cdc.subs))
		copy(subs, cdc.subs)
		cdc.mu.RUnlock()

		for _, sub := range subs {
			select {
			case sub <- event:
			default:
				// Channel full, skip
			}
		}
	}
}

