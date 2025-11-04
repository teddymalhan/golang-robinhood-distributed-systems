package models

import "time"

// Position represents a user's position in a stock
type Position struct {
	UserID      string    `json:"user_id"`
	Symbol      string    `json:"symbol"`
	Quantity    int       `json:"quantity"`
	AveragePrice float64  `json:"average_price"`
	RealizedPL  float64   `json:"realized_pl"`
	UpdatedAt   time.Time `json:"updated_at"`
}

