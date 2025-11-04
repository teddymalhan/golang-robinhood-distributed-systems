package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go-robinhood-distributed-systems/models"
)

// OrderMappingDB is a PostgreSQL database for order mappings (sharded on EXCHANGE_ORDER_ID)
type OrderMappingDB struct {
	pool *pgxpool.Pool
}

// NewOrderMappingDB creates a new OrderMappingDB instance
func NewOrderMappingDB() *OrderMappingDB {
	return &OrderMappingDB{
		pool: GetDB(),
	}
}

// CreateMapping creates a new order mapping
func (db *OrderMappingDB) CreateMapping(mapping *models.OrderMapping) error {
	ctx := context.Background()
	now := time.Now()
	mapping.CreatedAt = now
	mapping.UpdatedAt = now

	query := `
		INSERT INTO order_mappings (internal_order_id, exchange_order_id, exchange_name, publisher_id, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := db.pool.Exec(ctx, query,
		mapping.InternalOrderID,
		mapping.ExchangeOrderID,
		mapping.ExchangeName,
		mapping.PublisherID,
		mapping.Status,
		mapping.CreatedAt,
		mapping.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create mapping: %w", err)
	}

	return nil
}

// GetMappingByExchangeOrderID retrieves a mapping by exchange order ID
func (db *OrderMappingDB) GetMappingByExchangeOrderID(exchangeOrderID string) (*models.OrderMapping, error) {
	ctx := context.Background()

	query := `
		SELECT internal_order_id, exchange_order_id, exchange_name, publisher_id, status, created_at, updated_at
		FROM order_mappings
		WHERE exchange_order_id = $1
	`

	var mapping models.OrderMapping

	err := db.pool.QueryRow(ctx, query, exchangeOrderID).Scan(
		&mapping.InternalOrderID,
		&mapping.ExchangeOrderID,
		&mapping.ExchangeName,
		&mapping.PublisherID,
		&mapping.Status,
		&mapping.CreatedAt,
		&mapping.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get mapping: %w", err)
	}

	return &mapping, nil
}

// GetMappingByInternalOrderID retrieves a mapping by internal order ID
func (db *OrderMappingDB) GetMappingByInternalOrderID(internalOrderID string) (*models.OrderMapping, error) {
	ctx := context.Background()

	query := `
		SELECT internal_order_id, exchange_order_id, exchange_name, publisher_id, status, created_at, updated_at
		FROM order_mappings
		WHERE internal_order_id = $1
	`

	var mapping models.OrderMapping

	err := db.pool.QueryRow(ctx, query, internalOrderID).Scan(
		&mapping.InternalOrderID,
		&mapping.ExchangeOrderID,
		&mapping.ExchangeName,
		&mapping.PublisherID,
		&mapping.Status,
		&mapping.CreatedAt,
		&mapping.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to get mapping: %w", err)
	}

	return &mapping, nil
}

// UpdateMappingStatus updates the status of a mapping
func (db *OrderMappingDB) UpdateMappingStatus(exchangeOrderID string, status string) error {
	ctx := context.Background()

	query := `
		UPDATE order_mappings
		SET status = $1, updated_at = $2
		WHERE exchange_order_id = $3
	`

	result, err := db.pool.Exec(ctx, query, status, time.Now(), exchangeOrderID)
	if err != nil {
		return fmt.Errorf("failed to update mapping status: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

