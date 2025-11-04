package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go-robinhood-distributed-systems/models"
)

// PositionsDB is a PostgreSQL database for positions (sharded on USERID)
type PositionsDB struct {
	pool *pgxpool.Pool
}

// NewPositionsDB creates a new PositionsDB instance
func NewPositionsDB() *PositionsDB {
	return &PositionsDB{
		pool: GetDB(),
	}
}

// GetPosition retrieves a position for a user and symbol
func (db *PositionsDB) GetPosition(userID, symbol string) (*models.Position, error) {
	ctx := context.Background()

	query := `
		SELECT user_id, symbol, quantity, average_price, realized_pl, updated_at
		FROM positions
		WHERE user_id = $1 AND symbol = $2
	`

	var position models.Position

	err := db.pool.QueryRow(ctx, query, userID, symbol).Scan(
		&position.UserID,
		&position.Symbol,
		&position.Quantity,
		&position.AveragePrice,
		&position.RealizedPL,
		&position.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			// Return default position if not found
			return &models.Position{
				UserID:       userID,
				Symbol:       symbol,
				Quantity:     0,
				AveragePrice: 0,
				RealizedPL:   0,
				UpdatedAt:    time.Now(),
			}, nil
		}
		return nil, fmt.Errorf("failed to get position: %w", err)
	}

	return &position, nil
}

// UpdatePosition updates or creates a position
func (db *PositionsDB) UpdatePosition(position *models.Position) error {
	ctx := context.Background()

	// First, try to get existing position
	existing, err := db.GetPosition(position.UserID, position.Symbol)
	if err != nil {
		return fmt.Errorf("failed to get existing position: %w", err)
	}

	now := time.Now()

	// Update position logic (simplified)
	newQuantity := existing.Quantity + position.Quantity
	var newAveragePrice float64

	if newQuantity != 0 {
		// Simple average price calculation
		if position.Quantity > 0 {
			totalCost := existing.AveragePrice*float64(existing.Quantity-position.Quantity) + position.AveragePrice*float64(position.Quantity)
			newAveragePrice = totalCost / float64(newQuantity)
		} else {
			newAveragePrice = existing.AveragePrice
		}
	} else {
		newAveragePrice = 0
	}

	newRealizedPL := existing.RealizedPL + position.RealizedPL

	// Use UPSERT to insert or update
	query := `
		INSERT INTO positions (user_id, symbol, quantity, average_price, realized_pl, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (user_id, symbol)
		DO UPDATE SET
			quantity = $3,
			average_price = $4,
			realized_pl = $5,
			updated_at = $6
	`

	_, err = db.pool.Exec(ctx, query,
		position.UserID,
		position.Symbol,
		newQuantity,
		newAveragePrice,
		newRealizedPL,
		now,
	)

	if err != nil {
		return fmt.Errorf("failed to update position: %w", err)
	}

	position.Quantity = newQuantity
	position.AveragePrice = newAveragePrice
	position.RealizedPL = newRealizedPL
	position.UpdatedAt = now

	return nil
}

// GetPositionsByUserID retrieves all positions for a user
func (db *PositionsDB) GetPositionsByUserID(userID string) ([]*models.Position, error) {
	ctx := context.Background()

	query := `
		SELECT user_id, symbol, quantity, average_price, realized_pl, updated_at
		FROM positions
		WHERE user_id = $1
		ORDER BY symbol
	`

	rows, err := db.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get positions: %w", err)
	}
	defer rows.Close()

	positions := make([]*models.Position, 0)
	for rows.Next() {
		var position models.Position

		if err := rows.Scan(
			&position.UserID,
			&position.Symbol,
			&position.Quantity,
			&position.AveragePrice,
			&position.RealizedPL,
			&position.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan position: %w", err)
		}

		positions = append(positions, &position)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating positions: %w", err)
	}

	return positions, nil
}

