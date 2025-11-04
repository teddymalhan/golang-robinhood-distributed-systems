package db

import (
	"sync"
	"time"

	"go-robinhood-distributed-systems/models"
)

// OrderMappingDB is a mock in-memory database for order mappings (sharded on EXCHANGE_ORDER_ID)
type OrderMappingDB struct {
	mu                 sync.RWMutex
	mappings           map[string]*models.OrderMapping // key: exchangeOrderID
	byInternalOrderID  map[string]*models.OrderMapping // key: internalOrderID
}

// NewOrderMappingDB creates a new OrderMappingDB instance
func NewOrderMappingDB() *OrderMappingDB {
	return &OrderMappingDB{
		mappings:          make(map[string]*models.OrderMapping),
		byInternalOrderID: make(map[string]*models.OrderMapping),
	}
}

// CreateMapping creates a new order mapping
func (db *OrderMappingDB) CreateMapping(mapping *models.OrderMapping) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	mapping.CreatedAt = time.Now()
	mapping.UpdatedAt = time.Now()
	db.mappings[mapping.ExchangeOrderID] = mapping
	db.byInternalOrderID[mapping.InternalOrderID] = mapping
	return nil
}

// GetMappingByExchangeOrderID retrieves a mapping by exchange order ID
func (db *OrderMappingDB) GetMappingByExchangeOrderID(exchangeOrderID string) (*models.OrderMapping, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	mapping, exists := db.mappings[exchangeOrderID]
	if !exists {
		return nil, ErrNotFound
	}
	return mapping, nil
}

// GetMappingByInternalOrderID retrieves a mapping by internal order ID
func (db *OrderMappingDB) GetMappingByInternalOrderID(internalOrderID string) (*models.OrderMapping, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	mapping, exists := db.byInternalOrderID[internalOrderID]
	if !exists {
		return nil, ErrNotFound
	}
	return mapping, nil
}

// UpdateMappingStatus updates the status of a mapping
func (db *OrderMappingDB) UpdateMappingStatus(exchangeOrderID string, status string) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	mapping, exists := db.mappings[exchangeOrderID]
	if !exists {
		return ErrNotFound
	}

	mapping.Status = status
	mapping.UpdatedAt = time.Now()
	return nil
}

