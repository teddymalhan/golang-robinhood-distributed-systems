package db

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

var dbPool *pgxpool.Pool

// InitDB initializes the database connection pool
func InitDB() error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		// Default connection string
		dsn = "postgres://robinhood:robinhood@localhost:5432/robinhood_db?sslmode=disable"
	}

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		return fmt.Errorf("failed to create connection pool: %w", err)
	}

	// Test the connection
	if err := pool.Ping(context.Background()); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	dbPool = pool

	// Create tables
	if err := createTables(); err != nil {
		return fmt.Errorf("failed to create tables: %w", err)
	}

	return nil
}

// GetDB returns the database connection pool
func GetDB() *pgxpool.Pool {
	return dbPool
}

// CloseDB closes the database connection pool
func CloseDB() {
	if dbPool != nil {
		dbPool.Close()
	}
}

// createTables creates all necessary database tables
func createTables() error {
	ctx := context.Background()

	// Create orders table
	ordersTableSQL := `
	CREATE TABLE IF NOT EXISTS orders (
		order_id VARCHAR(255) PRIMARY KEY,
		user_id VARCHAR(255) NOT NULL,
		symbol VARCHAR(50) NOT NULL,
		order_type VARCHAR(20) NOT NULL,
		quantity INTEGER NOT NULL,
		price DOUBLE PRECISION,
		status VARCHAR(20) NOT NULL,
		created_at TIMESTAMP NOT NULL,
		updated_at TIMESTAMP NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id);
	`

	// Create order_mappings table
	mappingsTableSQL := `
	CREATE TABLE IF NOT EXISTS order_mappings (
		internal_order_id VARCHAR(255) PRIMARY KEY,
		exchange_order_id VARCHAR(255) NOT NULL UNIQUE,
		exchange_name VARCHAR(255) NOT NULL,
		publisher_id VARCHAR(255) NOT NULL,
		status VARCHAR(20) NOT NULL,
		created_at TIMESTAMP NOT NULL,
		updated_at TIMESTAMP NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_order_mappings_exchange_order_id ON order_mappings(exchange_order_id);
	`

	// Create positions table
	positionsTableSQL := `
	CREATE TABLE IF NOT EXISTS positions (
		user_id VARCHAR(255) NOT NULL,
		symbol VARCHAR(50) NOT NULL,
		quantity INTEGER NOT NULL,
		average_price DOUBLE PRECISION NOT NULL,
		realized_pl DOUBLE PRECISION NOT NULL DEFAULT 0,
		updated_at TIMESTAMP NOT NULL,
		PRIMARY KEY (user_id, symbol)
	);
	CREATE INDEX IF NOT EXISTS idx_positions_user_id ON positions(user_id);
	`

	if _, err := dbPool.Exec(ctx, ordersTableSQL); err != nil {
		return fmt.Errorf("failed to create orders table: %w", err)
	}

	if _, err := dbPool.Exec(ctx, mappingsTableSQL); err != nil {
		return fmt.Errorf("failed to create order_mappings table: %w", err)
	}

	if _, err := dbPool.Exec(ctx, positionsTableSQL); err != nil {
		return fmt.Errorf("failed to create positions table: %w", err)
	}

	return nil
}

