package db

import (
	"sync"
	"time"

	"go-robinhood-distributed-systems/models"
)

// OrdersDB is a mock in-memory database for orders (sharded on USERID)
type OrdersDB struct {
	mu     sync.RWMutex
	orders map[string]*models.Order // key: orderID
	byUser map[string][]string      // key: userID, value: orderIDs
}

// NewOrdersDB creates a new OrdersDB instance
func NewOrdersDB() *OrdersDB {
	return &OrdersDB{
		orders: make(map[string]*models.Order),
		byUser: make(map[string][]string),
	}
}

// CreateOrder creates a new order
func (db *OrdersDB) CreateOrder(order *models.Order) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	order.CreatedAt = time.Now()
	order.UpdatedAt = time.Now()
	db.orders[order.OrderID] = order
	db.byUser[order.UserID] = append(db.byUser[order.UserID], order.OrderID)
	return nil
}

// GetOrderByID retrieves an order by ID
func (db *OrdersDB) GetOrderByID(orderID string) (*models.Order, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	order, exists := db.orders[orderID]
	if !exists {
		return nil, ErrNotFound
	}
	return order, nil
}

// GetOrdersByUserID retrieves all orders for a user
func (db *OrdersDB) GetOrdersByUserID(userID string) ([]*models.Order, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	orderIDs, exists := db.byUser[userID]
	if !exists {
		return []*models.Order{}, nil
	}

	orders := make([]*models.Order, 0, len(orderIDs))
	for _, orderID := range orderIDs {
		if order, exists := db.orders[orderID]; exists {
			orders = append(orders, order)
		}
	}
	return orders, nil
}

// UpdateOrderStatus updates the status of an order
func (db *OrdersDB) UpdateOrderStatus(orderID string, status models.OrderStatus) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	order, exists := db.orders[orderID]
	if !exists {
		return ErrNotFound
	}

	order.Status = status
	order.UpdatedAt = time.Now()
	return nil
}

var ErrNotFound = &NotFoundError{}

type NotFoundError struct{}

func (e *NotFoundError) Error() string {
	return "not found"
}

