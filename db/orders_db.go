package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go-robinhood-distributed-systems/models"
)

// OrdersDB is a PostgreSQL database for orders (sharded on USERID)
type OrdersDB struct {
	pool *pgxpool.Pool
}

// NewOrdersDB creates a new OrdersDB instance
func NewOrdersDB() *OrdersDB {
	return &OrdersDB{
		pool: GetDB(),
	}
}

// CreateOrder creates a new order
func (db *OrdersDB) CreateOrder(order *models.Order) error {
	ctx := context.Background()
	now := time.Now()
	order.CreatedAt = now
	order.UpdatedAt = now

	query := `
		INSERT INTO orders (order_id, user_id, symbol, order_type, quantity, price, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	_, err := db.pool.Exec(ctx, query,
		order.OrderID,
		order.UserID,
		order.Symbol,
		string(order.OrderType),
		order.Quantity,
		order.Price,
		string(order.Status),
		order.CreatedAt,
		order.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create order: %w", err)
	}

	return nil
}

// GetOrderByID retrieves an order by ID
func (db *OrdersDB) GetOrderByID(orderID string) (*models.Order, error) {
	ctx := context.Background()

	query := `
		SELECT order_id, user_id, symbol, order_type, quantity, price, status, created_at, updated_at
		FROM orders
		WHERE order_id = $1
	`

	var order models.Order
	var orderTypeStr, statusStr string

	err := db.pool.QueryRow(ctx, query, orderID).Scan(
		&order.OrderID,
		&order.UserID,
		&order.Symbol,
		&orderTypeStr,
		&order.Quantity,
		&order.Price,
		&statusStr,
		&order.CreatedAt,
		&order.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	order.OrderType = models.OrderType(orderTypeStr)
	order.Status = models.OrderStatus(statusStr)

	return &order, nil
}

// GetOrdersByUserID retrieves all orders for a user
func (db *OrdersDB) GetOrdersByUserID(userID string) ([]*models.Order, error) {
	ctx := context.Background()

	query := `
		SELECT order_id, user_id, symbol, order_type, quantity, price, status, created_at, updated_at
		FROM orders
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := db.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get orders: %w", err)
	}
	defer rows.Close()

	orders := make([]*models.Order, 0)
	for rows.Next() {
		var order models.Order
		var orderTypeStr, statusStr string

		if err := rows.Scan(
			&order.OrderID,
			&order.UserID,
			&order.Symbol,
			&orderTypeStr,
			&order.Quantity,
			&order.Price,
			&statusStr,
			&order.CreatedAt,
			&order.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan order: %w", err)
		}

		order.OrderType = models.OrderType(orderTypeStr)
		order.Status = models.OrderStatus(statusStr)
		orders = append(orders, &order)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating orders: %w", err)
	}

	return orders, nil
}

// UpdateOrderStatus updates the status of an order
func (db *OrdersDB) UpdateOrderStatus(orderID string, status models.OrderStatus) error {
	ctx := context.Background()

	query := `
		UPDATE orders
		SET status = $1, updated_at = $2
		WHERE order_id = $3
	`

	result, err := db.pool.Exec(ctx, query, string(status), time.Now(), orderID)
	if err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

var ErrNotFound = &NotFoundError{}

type NotFoundError struct{}

func (e *NotFoundError) Error() string {
	return "not found"
}

