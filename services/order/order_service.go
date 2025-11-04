package order

import (
	"fmt"
	"time"

	"go-robinhood-distributed-systems/db"
	"go-robinhood-distributed-systems/kafka"
	"go-robinhood-distributed-systems/models"
	"go-robinhood-distributed-systems/services/gateway"
)

// Service handles order processing
type Service struct {
	ordersDB      *db.OrdersDB
	mappingDB     *db.OrderMappingDB
	gateway       *gateway.Gateway
	cdc           *kafka.CDC
	orderIDGen    int
}

// NewService creates a new order service
func NewService(ordersDB *db.OrdersDB, mappingDB *db.OrderMappingDB, gateway *gateway.Gateway, cdc *kafka.CDC) *Service {
	return &Service{
		ordersDB:  ordersDB,
		mappingDB: mappingDB,
		gateway:   gateway,
		cdc:       cdc,
	}
}

// CreateOrder creates a new order
func (s *Service) CreateOrder(req *models.CreateOrderRequest) (*models.Order, error) {
	// Validate order
	if req.Quantity <= 0 {
		return nil, fmt.Errorf("quantity must be positive")
	}
	if req.OrderType == models.OrderTypeLimit && req.Price <= 0 {
		return nil, fmt.Errorf("price must be positive for limit orders")
	}

	// Generate order ID
	s.orderIDGen++
	orderID := fmt.Sprintf("ORD-%d", s.orderIDGen)

	// Create order
	order := &models.Order{
		OrderID:   orderID,
		UserID:    req.UserID,
		Symbol:    req.Symbol,
		OrderType: req.OrderType,
		Quantity:  req.Quantity,
		Price:     req.Price,
		Status:    models.OrderStatusPending,
	}

	// Save to Orders DB
	if err := s.ordersDB.CreateOrder(order); err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	// Publish event to Kafka CDC
	event := &models.OrderEvent{
		EventType: "ORDER_CREATED",
		OrderID:   order.OrderID,
		UserID:    order.UserID,
		Symbol:    order.Symbol,
		Quantity:  order.Quantity,
		Price:     order.Price,
		Status:    string(order.Status),
		Timestamp: time.Now(),
	}
	if err := s.cdc.Publish(event); err != nil {
		// Log error but don't fail the order creation
		fmt.Printf("Failed to publish event: %v\n", err)
	}

	// Route to gateway
	exchangeOrderID, publisherID, err := s.gateway.RouteOrder(order)
	if err != nil {
		// Update order status to failed
		order.Status = models.OrderStatusCancelled
		s.ordersDB.UpdateOrderStatus(order.OrderID, models.OrderStatusCancelled)
		return nil, fmt.Errorf("failed to route order: %w", err)
	}

	// Create order mapping
	mapping := &models.OrderMapping{
		InternalOrderID: order.OrderID,
		ExchangeOrderID: exchangeOrderID,
		ExchangeName:    "", // Will be set by publisher
		PublisherID:     publisherID,
		Status:          "SUBMITTED",
	}
	if err := s.mappingDB.CreateMapping(mapping); err != nil {
		return nil, fmt.Errorf("failed to create order mapping: %w", err)
	}

	// Update order status
	order.Status = models.OrderStatusSubmitted
	s.ordersDB.UpdateOrderStatus(order.OrderID, models.OrderStatusSubmitted)

	// Publish submitted event
	event = &models.OrderEvent{
		EventType: "ORDER_SUBMITTED",
		OrderID:   order.OrderID,
		UserID:    order.UserID,
		Symbol:    order.Symbol,
		Quantity:  order.Quantity,
		Price:     order.Price,
		Status:    string(order.Status),
		Timestamp: time.Now(),
	}
	s.cdc.Publish(event)

	return order, nil
}

// GetOrder retrieves an order by ID
func (s *Service) GetOrder(orderID string) (*models.Order, error) {
	return s.ordersDB.GetOrderByID(orderID)
}

// GetOrdersByUserID retrieves all orders for a user
func (s *Service) GetOrdersByUserID(userID string) ([]*models.Order, error) {
	return s.ordersDB.GetOrdersByUserID(userID)
}

