package models

import "time"

// PriceUpdate represents a real-time price update
type PriceUpdate struct {
	Symbol    string    `json:"symbol"`
	Price     float64   `json:"price"`
	Timestamp time.Time `json:"timestamp"`
}

// SubscribeRequest represents a request to subscribe to price updates
type SubscribeRequest struct {
	UserID string   `json:"user_id"`
	Symbols []string `json:"symbols"`
}

