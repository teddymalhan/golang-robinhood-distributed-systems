package handlers

import (
	"log"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	"go-robinhood-distributed-systems/models"
	"go-robinhood-distributed-systems/services/pricing"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for MVP
	},
}

// PricingHandler handles WebSocket connections for pricing
type PricingHandler struct {
	pricingService *pricing.Service
}

// NewPricingHandler creates a new pricing handler
func NewPricingHandler(pricingService *pricing.Service) *PricingHandler {
	return &PricingHandler{
		pricingService: pricingService,
	}
}

// HandleWebSocket handles WebSocket connections for price updates
func (h *PricingHandler) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	defer conn.Close()

	// Read initial subscription message
	var subscribeReq models.SubscribeRequest
	if err := conn.ReadJSON(&subscribeReq); err != nil {
		log.Printf("Failed to read subscription: %v", err)
		return
	}

	log.Printf("User %s subscribed to symbols: %v", subscribeReq.UserID, subscribeReq.Symbols)

	// Subscribe to pricing updates
	priceChan, err := h.pricingService.Subscribe(subscribeReq.UserID, subscribeReq.Symbols)
	if err != nil {
		log.Printf("Failed to subscribe: %v", err)
		return
	}
	defer h.pricingService.Unsubscribe(subscribeReq.UserID)

	// Send initial prices
	for _, symbol := range subscribeReq.Symbols {
		price, err := h.pricingService.GetPrice(symbol)
		if err == nil {
			update := &models.PriceUpdate{
				Symbol:    symbol,
				Price:     price,
				Timestamp: time.Now(),
			}
			if err := conn.WriteJSON(update); err != nil {
				log.Printf("Failed to send initial price: %v", err)
				return
			}
		}
	}

	// Send updates as they arrive
	for {
		select {
		case update := <-priceChan:
			if err := conn.WriteJSON(update); err != nil {
				log.Printf("Failed to send price update: %v", err)
				return
			}
		case <-time.After(30 * time.Second):
			// Send ping to keep connection alive
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

