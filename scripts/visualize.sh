#!/bin/bash

# Visualization helper script - Opens Jaeger UI and provides helpful links

set -euo pipefail

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m'

JAEGER_URL="http://localhost:16686"
APP_URL="http://localhost:8080"

echo -e "${BLUE}📊 Distributed Tracing Visualization${NC}"
echo ""

# Check if Jaeger is running
if ! curl -s "${JAEGER_URL}" > /dev/null 2>&1; then
    echo -e "${YELLOW}⚠️  Jaeger is not running. Starting it...${NC}"
    docker-compose up -d jaeger
    sleep 3
fi

# Check if application is running
if ! curl -s "${APP_URL}/health" > /dev/null 2>&1; then
    echo -e "${YELLOW}⚠️  Application is not running. Please start it first.${NC}"
    echo "   Run: make start or ./scripts/run.sh start"
    exit 1
fi

echo -e "${GREEN}✅ Services are running${NC}"
echo ""

# Open Jaeger UI in browser (platform-specific)
echo "Opening Jaeger UI in your browser..."
if [[ "$OSTYPE" == "darwin"* ]]; then
    # macOS
    open "${JAEGER_URL}"
elif [[ "$OSTYPE" == "linux-gnu"* ]]; then
    # Linux
    xdg-open "${JAEGER_URL}" 2>/dev/null || echo "Please open ${JAEGER_URL} manually"
elif [[ "$OSTYPE" == "msys" || "$OSTYPE" == "cygwin" ]]; then
    # Windows
    start "${JAEGER_URL}"
else
    echo "Please open ${JAEGER_URL} manually in your browser"
fi

echo ""
echo "📊 Jaeger UI: ${JAEGER_URL}"
echo ""
echo "How to view traces:"
echo "   1. In Jaeger UI, select service: ${BLUE}robinhood-distributed-systems${NC}"
echo "   2. Click '${GREEN}Find Traces${NC}' to see all traces"
echo "   3. Click on any trace to see the detailed span tree"
echo ""
echo "💡 Tips:"
echo "   - Use 'Operation' filter to see specific operations"
echo "   - Click on spans to see detailed attributes"
echo "   - Look for error spans (marked in red)"
echo "   - Check timing information to identify bottlenecks"
echo ""
echo "🔗 Quick Links:"
echo "   - Jaeger UI: ${JAEGER_URL}"
echo "   - Application: ${APP_URL}"
echo "   - Health Check: ${APP_URL}/health"
echo "   - Create Order: curl -X POST ${APP_URL}/orders -H 'Content-Type: application/json' -d '{\"user_id\":\"test\",\"symbol\":\"AAPL\",\"order_type\":\"MARKET\",\"quantity\":100,\"price\":150.0}'"
echo ""

