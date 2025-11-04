package models

import (
	"time"
)

// OrderType represents the type of order
type OrderType string

const (
	OrderTypeMarket OrderType = "MARKET"
	OrderTypeLimit  OrderType = "LIMIT"
)

// OrderStatus represents the status of an order
type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "PENDING"
	OrderStatusSubmitted OrderStatus = "SUBMITTED"
	OrderStatusFilled    OrderStatus = "FILLED"
	OrderStatusCancelled OrderStatus = "CANCELLED"
)

// Order represents a trading order
type Order struct {
	OrderID     string      `json:"order_id"`
	UserID      string      `json:"user_id"`
	Symbol      string      `json:"symbol"`
	OrderType   OrderType   `json:"order_type"`
	Quantity    int         `json:"quantity"`
	Price       float64     `json:"price,omitempty"` // Only for limit orders
	Status      OrderStatus `json:"status"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

// CreateOrderRequest represents a request to create an order
type CreateOrderRequest struct {
	UserID    string    `json:"user_id"`
	Symbol    string    `json:"symbol"`
	OrderType OrderType `json:"order_type"`
	Quantity  int       `json:"quantity"`
	Price     float64   `json:"price,omitempty"` // Only for limit orders
}

// OrderMapping maps internal order ID to exchange order ID
type OrderMapping struct {
	InternalOrderID string    `json:"internal_order_id"`
	ExchangeOrderID string    `json:"exchange_order_id"`
	ExchangeName    string    `json:"exchange_name"`
	PublisherID     string    `json:"publisher_id"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

