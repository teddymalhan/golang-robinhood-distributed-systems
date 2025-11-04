package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"go-robinhood-distributed-systems/models"
	"go-robinhood-distributed-systems/services/order"
	"go-robinhood-distributed-systems/tracing"
	"go.opentelemetry.io/otel/attribute"
)

// OrderHandler handles HTTP requests for orders
type OrderHandler struct {
	orderService *order.Service
}

// NewOrderHandler creates a new order handler
func NewOrderHandler(orderService *order.Service) *OrderHandler {
	return &OrderHandler{
		orderService: orderService,
	}
}

// CreateOrder handles POST /orders
func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracing.StartSpan(r.Context(), "order_handler.CreateOrder")
	defer span.End()

	if r.Method != http.MethodPost {
		span.RecordError(fmt.Errorf("method not allowed"))
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		span.RecordError(err)
		span.SetAttributes(attribute.String("error", err.Error()))
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	span.SetAttributes(
		attribute.String("user_id", req.UserID),
		attribute.String("symbol", req.Symbol),
		attribute.Int("quantity", req.Quantity),
		attribute.Float64("price", req.Price),
		attribute.String("order_type", string(req.OrderType)),
	)

	order, err := h.orderService.CreateOrder(ctx, &req)
	if err != nil {
		span.RecordError(err)
		span.SetAttributes(attribute.String("error", err.Error()))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	span.SetAttributes(
		attribute.String("order_id", order.OrderID),
		attribute.String("order_status", string(order.Status)),
	)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(order)
}

// GetOrder handles GET /orders/:id
func (h *OrderHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracing.StartSpan(r.Context(), "order_handler.GetOrder")
	defer span.End()

	if r.Method != http.MethodGet {
		span.RecordError(fmt.Errorf("method not allowed"))
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	orderID := r.URL.Query().Get("id")
	if orderID == "" {
		span.RecordError(fmt.Errorf("order ID is required"))
		http.Error(w, "Order ID is required", http.StatusBadRequest)
		return
	}

	span.SetAttributes(attribute.String("order_id", orderID))

	order, err := h.orderService.GetOrder(ctx, orderID)
	if err != nil {
		span.RecordError(err)
		span.SetAttributes(attribute.String("error", err.Error()))
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	span.SetAttributes(
		attribute.String("order_status", string(order.Status)),
		attribute.String("user_id", order.UserID),
	)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(order)
}

// GetOrdersByUser handles GET /orders/user/:userID
func (h *OrderHandler) GetOrdersByUser(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracing.StartSpan(r.Context(), "order_handler.GetOrdersByUser")
	defer span.End()

	if r.Method != http.MethodGet {
		span.RecordError(fmt.Errorf("method not allowed"))
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		span.RecordError(fmt.Errorf("user ID is required"))
		http.Error(w, "User ID is required", http.StatusBadRequest)
		return
	}

	span.SetAttributes(attribute.String("user_id", userID))

	orders, err := h.orderService.GetOrdersByUserID(ctx, userID)
	if err != nil {
		span.RecordError(err)
		span.SetAttributes(attribute.String("error", err.Error()))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	span.SetAttributes(attribute.Int("orders_count", len(orders)))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(orders)
}

