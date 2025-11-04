package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"go-robinhood-distributed-systems/db"
	"go-robinhood-distributed-systems/handlers"
	"go-robinhood-distributed-systems/kafka"
	"go-robinhood-distributed-systems/models"
	"go-robinhood-distributed-systems/services/exchange"
	"go-robinhood-distributed-systems/services/gateway"
	"go-robinhood-distributed-systems/services/order"
	"go-robinhood-distributed-systems/services/pricing"
	"go-robinhood-distributed-systems/services/publisher"
	"go-robinhood-distributed-systems/services/stream"
	"go-robinhood-distributed-systems/tracing"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

const orderFilledLogMsg = "Order %s filled on exchange %s"

func main() {
	log.Println("Starting Robinhood Distributed Systems MVP...")

	// Initialize tracing
	serviceName := "robinhood-distributed-systems"
	if err := tracing.Init(serviceName); err != nil {
		log.Fatalf("Failed to initialize tracing: %v", err)
	}
	defer func() {
		if err := tracing.Shutdown(context.Background()); err != nil {
			log.Printf("Failed to shutdown tracing: %v", err)
		}
	}()

	// Initialize database connection
	if err := db.InitDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.CloseDB()

	// Initialize databases
	ordersDB := db.NewOrdersDB()
	mappingDB := db.NewOrderMappingDB()
	positionsDB := db.NewPositionsDB()

	// Initialize Kafka CDC
	cdc := kafka.NewCDC()
	defer func() {
		if err := cdc.Close(); err != nil {
			log.Printf("Error closing CDC: %v", err)
		}
	}()

	// Initialize exchanges
	exchangeA1 := exchange.NewMockExchange("Exchange-A-Shard-1")
	exchangeB := exchange.NewMockExchange("Exchange-B")
	exchangeA2 := exchange.NewMockExchange("Exchange-A-Shard-2")

	// Set up callbacks for exchanges to publish ORDER_FILLED events
	exchangeA1.SetOrderFilledCallback(func(ctx context.Context, order *models.Order, exchangeOrderID string) {
		event := &models.OrderEvent{
			EventType: "ORDER_FILLED",
			OrderID:   order.OrderID,
			UserID:    order.UserID,
			Symbol:    order.Symbol,
			Quantity:  order.Quantity,
			Price:     order.Price,
			Status:    string(order.Status),
			Timestamp: order.UpdatedAt,
		}
		cdc.Publish(ctx, event)
		log.Printf(orderFilledLogMsg, order.OrderID, exchangeA1.GetName())
	})

	exchangeB.SetOrderFilledCallback(func(ctx context.Context, order *models.Order, exchangeOrderID string) {
		event := &models.OrderEvent{
			EventType: "ORDER_FILLED",
			OrderID:   order.OrderID,
			UserID:    order.UserID,
			Symbol:    order.Symbol,
			Quantity:  order.Quantity,
			Price:     order.Price,
			Status:    string(order.Status),
			Timestamp: order.UpdatedAt,
		}
		cdc.Publish(ctx, event)
		log.Printf(orderFilledLogMsg, order.OrderID, exchangeB.GetName())
	})

	exchangeA2.SetOrderFilledCallback(func(ctx context.Context, order *models.Order, exchangeOrderID string) {
		event := &models.OrderEvent{
			EventType: "ORDER_FILLED",
			OrderID:   order.OrderID,
			UserID:    order.UserID,
			Symbol:    order.Symbol,
			Quantity:  order.Quantity,
			Price:     order.Price,
			Status:    string(order.Status),
			Timestamp: order.UpdatedAt,
		}
		cdc.Publish(ctx, event)
		log.Printf(orderFilledLogMsg, order.OrderID, exchangeA2.GetName())
	})

	// Initialize publishers
	publisher1 := publisher.NewPublisher("Publisher-1", exchangeA1)
	publisher2 := publisher.NewPublisher("Publisher-2", exchangeB)
	publisher3 := publisher.NewPublisher("Publisher-3", exchangeA2)

	// Initialize gateway
	gateway := gateway.NewGateway()
	gateway.AddPublisher(publisher1)
	gateway.AddPublisher(publisher2)
	gateway.AddPublisher(publisher3)

	// Initialize order service
	orderService := order.NewService(ordersDB, mappingDB, gateway, cdc)

	// Initialize stream consumer
	streamConsumer := stream.NewConsumer(cdc, positionsDB)
	streamConsumer.Start()
	defer streamConsumer.Stop()

	// Initialize pricing service
	pricingService := pricing.NewService()
	defer pricingService.Stop()

	// Initialize handlers
	orderHandler := handlers.NewOrderHandler(orderService)
	pricingHandler := handlers.NewPricingHandler(pricingService)

	// Setup HTTP routes with OpenTelemetry instrumentation
	mux := http.NewServeMux()
	
	mux.HandleFunc("/orders", otelhttp.NewHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			orderHandler.CreateOrder(w, r)
		case http.MethodGet:
			if r.URL.Query().Get("id") != "" {
				orderHandler.GetOrder(w, r)
			} else if r.URL.Query().Get("user_id") != "" {
				orderHandler.GetOrdersByUser(w, r)
			} else {
				http.Error(w, "Missing required parameter", http.StatusBadRequest)
			}
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}), "orders").ServeHTTP)

	mux.HandleFunc("/pricing/ws", otelhttp.NewHandler(http.HandlerFunc(pricingHandler.HandleWebSocket), "pricing_ws").ServeHTTP)

	// Health check endpoint
	mux.HandleFunc("/health", otelhttp.NewHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "OK")
	}), "health").ServeHTTP)

	http.Handle("/", mux)

	// Start HTTP server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	log.Println("Endpoints:")
	log.Println("  POST   /orders - Create a new order")
	log.Println("  GET    /orders?id=<order_id> - Get order by ID")
	log.Println("  GET    /orders?user_id=<user_id> - Get orders by user ID")
	log.Println("  WS     /pricing/ws - WebSocket connection for price updates")
	log.Println("  GET    /health - Health check")

	go func() {
		if err := http.ListenAndServe(":"+port, nil); err != nil {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down gracefully...")
}
