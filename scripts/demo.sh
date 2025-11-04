#!/bin/bash

# Demo script to generate traces and visualize them

set -euo pipefail

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m'

BASE_URL="http://localhost:8080"
JAEGER_URL="http://localhost:16686"

echo -e "${BLUE}📝 Distributed Tracing Demo${NC}"
echo ""

# Check if services are running
echo "Checking services..."
if ! curl -s "${BASE_URL}/health" > /dev/null 2>&1; then
    echo -e "${YELLOW}⚠️  Application is not running. Please start it first with: make start${NC}"
    exit 1
fi

echo -e "${GREEN}✅ Services are running${NC}"
echo ""

# Create test orders to generate traces
echo "Creating test orders to generate traces..."
echo ""

# Order 1
echo "📦 Order 1: Buy 100 shares of AAPL"
ORDER1=$(curl -s -X POST "${BASE_URL}/orders" \
    -H "Content-Type: application/json" \
    -d '{
        "user_id": "user123",
        "symbol": "AAPL",
        "order_type": "MARKET",
        "quantity": 100,
        "price": 150.0
    }')

echo "$ORDER1" | jq '.' 2>/dev/null || echo "$ORDER1"
echo ""

sleep 1

# Order 2
echo "📦 Order 2: Buy 50 shares of GOOGL"
ORDER2=$(curl -s -X POST "${BASE_URL}/orders" \
    -H "Content-Type: application/json" \
    -d '{
        "user_id": "user456",
        "symbol": "GOOGL",
        "order_type": "LIMIT",
        "quantity": 50,
        "price": 2800.0
    }')

echo "$ORDER2" | jq '.' 2>/dev/null || echo "$ORDER2"
echo ""

sleep 1

# Order 3
echo "📦 Order 3: Buy 200 shares of MSFT"
ORDER3=$(curl -s -X POST "${BASE_URL}/orders" \
    -H "Content-Type: application/json" \
    -d '{
        "user_id": "user123",
        "symbol": "MSFT",
        "order_type": "MARKET",
        "quantity": 200,
        "price": 350.0
    }')

echo "$ORDER3" | jq '.' 2>/dev/null || echo "$ORDER3"
echo ""

sleep 2

# Wait for order execution and trace generation
echo "⏳ Waiting for order execution and trace generation..."
sleep 3

echo ""
echo -e "${GREEN}✅ Demo orders created!${NC}"
echo ""
echo "📊 View traces in Jaeger UI:"
echo "   ${JAEGER_URL}"
echo ""
echo "Steps to view traces:"
echo "   1. Open ${JAEGER_URL} in your browser"
echo "   2. Select service: robinhood-distributed-systems"
echo "   3. Click 'Find Traces'"
echo "   4. Click on any trace to see the detailed span tree"
echo ""
echo "💡 Tip: You can also query orders:"
echo "   curl ${BASE_URL}/orders?user_id=user123"
echo ""

