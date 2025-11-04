package db

import (
	"sync"
	"time"

	"go-robinhood-distributed-systems/models"
)

// PositionsDB is a mock in-memory database for positions (sharded on USERID)
type PositionsDB struct {
	mu        sync.RWMutex
	positions map[string]*models.Position // key: userID_symbol
}

// NewPositionsDB creates a new PositionsDB instance
func NewPositionsDB() *PositionsDB {
	return &PositionsDB{
		positions: make(map[string]*models.Position),
	}
}

// GetPosition retrieves a position for a user and symbol
func (db *PositionsDB) GetPosition(userID, symbol string) (*models.Position, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	key := userID + "_" + symbol
	position, exists := db.positions[key]
	if !exists {
		return &models.Position{
			UserID:      userID,
			Symbol:      symbol,
			Quantity:    0,
			AveragePrice: 0,
			RealizedPL:  0,
			UpdatedAt:   time.Now(),
		}, nil
	}
	return position, nil
}

// UpdatePosition updates or creates a position
func (db *PositionsDB) UpdatePosition(position *models.Position) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	key := position.UserID + "_" + position.Symbol
	existing, exists := db.positions[key]

	if !exists {
		position.UpdatedAt = time.Now()
		db.positions[key] = position
		return nil
	}

	// Update position logic (simplified)
	existing.Quantity += position.Quantity
	if existing.Quantity != 0 {
		// Simple average price calculation
		if position.Quantity > 0 {
			totalCost := existing.AveragePrice*float64(existing.Quantity-position.Quantity) + position.AveragePrice*float64(position.Quantity)
			existing.AveragePrice = totalCost / float64(existing.Quantity)
		}
	}
	existing.RealizedPL += position.RealizedPL
	existing.UpdatedAt = time.Now()

	return nil
}

// GetPositionsByUserID retrieves all positions for a user
func (db *PositionsDB) GetPositionsByUserID(userID string) ([]*models.Position, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	positions := make([]*models.Position, 0)
	prefix := userID + "_"
	for key, position := range db.positions {
		if len(key) > len(prefix) && key[:len(prefix)] == prefix {
			positions = append(positions, position)
		}
	}
	return positions, nil
}

