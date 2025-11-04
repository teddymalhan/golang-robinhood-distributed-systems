package exchange

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go-robinhood-distributed-systems/models"
	"go-robinhood-distributed-systems/tracing"
	"go.opentelemetry.io/otel/attribute"
)

// OrderFilledCallback is called when an order is filled
type OrderFilledCallback func(ctx context.Context, order *models.Order, exchangeOrderID string)

// Exchange represents a trading exchange
type Exchange interface {
	SubmitOrder(ctx context.Context, order *models.Order) (string, error) // Returns exchange order ID
	GetName() string
	SetOrderFilledCallback(callback OrderFilledCallback)
}

// MockExchange is a mock implementation of an exchange
type MockExchange struct {
	name        string
	mu          sync.RWMutex
	orders      map[string]*models.Order // key: exchangeOrderID
	orderIDGen  int
	callback    OrderFilledCallback
}

// NewMockExchange creates a new mock exchange
func NewMockExchange(name string) *MockExchange {
	return &MockExchange{
		name:   name,
		orders: make(map[string]*models.Order),
	}
}

// SetOrderFilledCallback sets the callback for when orders are filled
func (e *MockExchange) SetOrderFilledCallback(callback OrderFilledCallback) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.callback = callback
}

// GetName returns the exchange name
func (e *MockExchange) GetName() string {
	return e.name
}

// SubmitOrder submits an order to the exchange
func (e *MockExchange) SubmitOrder(ctx context.Context, order *models.Order) (string, error) {
	ctx, span := tracing.StartSpan(ctx, "exchange.SubmitOrder")
	defer span.End()

	span.SetAttributes(
		attribute.String("exchange_name", e.name),
		attribute.String("order_id", order.OrderID),
		attribute.String("symbol", order.Symbol),
		attribute.String("order_type", string(order.OrderType)),
	)

	e.mu.Lock()
	e.orderIDGen++
	exchangeOrderID := fmt.Sprintf("%s-%d", e.name, e.orderIDGen)

	// Copy order and set exchange order ID
	exchangeOrder := *order
	exchangeOrder.Status = models.OrderStatusSubmitted

	e.orders[exchangeOrderID] = &exchangeOrder
	e.mu.Unlock()

	span.SetAttributes(attribute.String("exchange_order_id", exchangeOrderID))

	// Simulate async order execution
	go e.simulateOrderExecution(ctx, exchangeOrderID, &exchangeOrder)

	return exchangeOrderID, nil
}

// simulateOrderExecution simulates order execution after a delay
func (e *MockExchange) simulateOrderExecution(ctx context.Context, exchangeOrderID string, order *models.Order) {
	ctx, span := tracing.StartSpan(ctx, "exchange.simulateOrderExecution")
	defer span.End()

	span.SetAttributes(
		attribute.String("exchange_order_id", exchangeOrderID),
		attribute.String("order_id", order.OrderID),
	)

	time.Sleep(2 * time.Second) // Simulate processing time

	e.mu.Lock()
	var filledOrder *models.Order
	if order, exists := e.orders[exchangeOrderID]; exists {
		order.Status = models.OrderStatusFilled
		order.UpdatedAt = time.Now()
		filledOrder = order
	}
	callback := e.callback
	e.mu.Unlock()

	span.SetAttributes(attribute.String("order_status", string(filledOrder.Status)))

	// Call callback if set
	if filledOrder != nil && callback != nil {
		callback(ctx, filledOrder, exchangeOrderID)
	}
}

// GetOrderStatus returns the status of an order
func (e *MockExchange) GetOrderStatus(exchangeOrderID string) (*models.Order, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	order, exists := e.orders[exchangeOrderID]
	if !exists {
		return nil, fmt.Errorf("order not found")
	}
	return order, nil
}

