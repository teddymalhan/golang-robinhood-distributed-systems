package models

import "time"

// OrderEvent represents an event published to Kafka CDC
type OrderEvent struct {
	EventType string    `json:"event_type"` // ORDER_CREATED, ORDER_FILLED, etc.
	OrderID   string    `json:"order_id"`
	UserID    string    `json:"user_id"`
	Symbol    string    `json:"symbol"`
	Quantity  int       `json:"quantity"`
	Price     float64   `json:"price"`
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
}

