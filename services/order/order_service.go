package order

import (
	"context"
	"fmt"
	"time"

	"go-robinhood-distributed-systems/db"
	"go-robinhood-distributed-systems/kafka"
	"go-robinhood-distributed-systems/models"
	"go-robinhood-distributed-systems/services/gateway"
	"go-robinhood-distributed-systems/tracing"
	"go.opentelemetry.io/otel/attribute"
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
func (s *Service) CreateOrder(ctx context.Context, req *models.CreateOrderRequest) (*models.Order, error) {
	ctx, span := tracing.StartSpan(ctx, "order_service.CreateOrder")
	defer span.End()

	span.SetAttributes(
		attribute.String("user_id", req.UserID),
		attribute.String("symbol", req.Symbol),
		attribute.Int("quantity", req.Quantity),
		attribute.Float64("price", req.Price),
		attribute.String("order_type", string(req.OrderType)),
	)

	// Validate order
	if req.Quantity <= 0 {
		err := fmt.Errorf("quantity must be positive")
		span.RecordError(err)
		return nil, err
	}
	if req.OrderType == models.OrderTypeLimit && req.Price <= 0 {
		err := fmt.Errorf("price must be positive for limit orders")
		span.RecordError(err)
		return nil, err
	}

	// Generate order ID
	s.orderIDGen++
	orderID := fmt.Sprintf("ORD-%d", s.orderIDGen)
	span.SetAttributes(attribute.String("order_id", orderID))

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
	ctx, dbSpan := tracing.StartSpan(ctx, "order_service.save_to_db")
	if err := s.ordersDB.CreateOrder(order); err != nil {
		dbSpan.RecordError(err)
		dbSpan.End()
		span.RecordError(err)
		return nil, fmt.Errorf("failed to create order: %w", err)
	}
	dbSpan.End()

	// Publish event to Kafka CDC
	ctx, cdcSpan := tracing.StartSpan(ctx, "order_service.publish_order_created")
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
	if err := s.cdc.Publish(ctx, event); err != nil {
		cdcSpan.RecordError(err)
		fmt.Printf("Failed to publish event: %v\n", err)
	}
	cdcSpan.End()

	// Route to gateway
	ctx, gatewaySpan := tracing.StartSpan(ctx, "order_service.route_to_gateway")
	exchangeOrderID, publisherID, err := s.gateway.RouteOrder(ctx, order)
	if err != nil {
		gatewaySpan.RecordError(err)
		gatewaySpan.End()
		// Update order status to failed
		order.Status = models.OrderStatusCancelled
		s.ordersDB.UpdateOrderStatus(order.OrderID, models.OrderStatusCancelled)
		span.RecordError(err)
		return nil, fmt.Errorf("failed to route order: %w", err)
	}
	gatewaySpan.SetAttributes(
		attribute.String("exchange_order_id", exchangeOrderID),
		attribute.String("publisher_id", publisherID),
	)
	gatewaySpan.End()

	// Create order mapping
	ctx, mappingSpan := tracing.StartSpan(ctx, "order_service.create_mapping")
	mapping := &models.OrderMapping{
		InternalOrderID: order.OrderID,
		ExchangeOrderID: exchangeOrderID,
		ExchangeName:    "", // Will be set by publisher
		PublisherID:     publisherID,
		Status:          "SUBMITTED",
	}
	if err := s.mappingDB.CreateMapping(mapping); err != nil {
		mappingSpan.RecordError(err)
		mappingSpan.End()
		span.RecordError(err)
		return nil, fmt.Errorf("failed to create order mapping: %w", err)
	}
	mappingSpan.End()

	// Update order status
	order.Status = models.OrderStatusSubmitted
	s.ordersDB.UpdateOrderStatus(order.OrderID, models.OrderStatusSubmitted)

	// Publish submitted event
	ctx, submitSpan := tracing.StartSpan(ctx, "order_service.publish_order_submitted")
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
	s.cdc.Publish(ctx, event)
	submitSpan.End()

	span.SetAttributes(
		attribute.String("order_status", string(order.Status)),
		attribute.String("exchange_order_id", exchangeOrderID),
	)

	return order, nil
}

// GetOrder retrieves an order by ID
func (s *Service) GetOrder(ctx context.Context, orderID string) (*models.Order, error) {
	ctx, span := tracing.StartSpan(ctx, "order_service.GetOrder")
	defer span.End()

	span.SetAttributes(attribute.String("order_id", orderID))

	order, err := s.ordersDB.GetOrderByID(orderID)
	if err != nil {
		span.RecordError(err)
		return nil, err
	}

	span.SetAttributes(
		attribute.String("order_status", string(order.Status)),
		attribute.String("user_id", order.UserID),
	)

	return order, nil
}

// GetOrdersByUserID retrieves all orders for a user
func (s *Service) GetOrdersByUserID(ctx context.Context, userID string) ([]*models.Order, error) {
	ctx, span := tracing.StartSpan(ctx, "order_service.GetOrdersByUserID")
	defer span.End()

	span.SetAttributes(attribute.String("user_id", userID))

	orders, err := s.ordersDB.GetOrdersByUserID(userID)
	if err != nil {
		span.RecordError(err)
		return nil, err
	}

	span.SetAttributes(attribute.Int("orders_count", len(orders)))

	return orders, nil
}

