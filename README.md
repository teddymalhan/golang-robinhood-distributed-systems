# Robinhood Trading System MVP

A distributed trading platform built in Go that handles order processing, real-time pricing, and position management. Think of it as a simplified Robinhood backend with multiple exchanges, event-driven architecture, and distributed tracing.

## What This Does

When you place an order, it goes through several services:
- Order gets validated and stored
- Routes to one of three mock exchanges via publishers
- Exchange simulates execution (takes ~2 seconds)
- Position updates automatically via Kafka CDC events
- You can also subscribe to real-time price updates via WebSocket

All of this is instrumented with OpenTelemetry so you can see exactly what's happening in Jaeger.

## Quick Start

```bash
# Start everything (Jaeger + app)
make start

# Open Jaeger UI
./scripts/visualize.sh

# Create a test order to see traces
make demo-trace
```

That's it. The app runs on `http://localhost:8080` and Jaeger is at `http://localhost:16686`.

## Installation

You'll need:
- Go 1.21+
- Docker and Docker Compose (for Jaeger)
- Make (optional but recommended)

Then:

```bash
# Install dependencies
go mod tidy

# Build
make build
# or
go build -o bin/robinhood-mvp
```

## Running the System

**Easiest way:**
```bash
make start
```

This starts Jaeger in Docker and runs the application. Check status with `make status`.

**Manual approach:**
```bash
# Start Jaeger
docker-compose up -d

# Run the app
go run main.go
```

The server starts on port 8080 (or whatever `PORT` env var is set to).

## API Reference

### Create Order

```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user123",
    "symbol": "AAPL",
    "order_type": "MARKET",
    "quantity": 100
  }'
```

For limit orders, add a `price` field. Response includes an `order_id` you can use to check status.

### Get Order

```bash
# By order ID
curl http://localhost:8080/orders?id=ORD-1

# By user ID
curl http://localhost:8080/orders?user_id=user123
```

Orders transition from `SUBMITTED` → `FILLED` after about 2 seconds (that's the simulated exchange delay).

### Real-time Price Updates

Connect via WebSocket to `ws://localhost:8080/pricing/ws` and send:

```json
{
  "user_id": "user123",
  "symbols": ["AAPL", "GOOGL", "MSFT", "TSLA"]
}
```

You'll get price updates every 2 seconds. Test it with `wscat`:

```bash
npm install -g wscat
wscat -c ws://localhost:8080/pricing/ws
```

Then paste the JSON above.

### Health Check

```bash
curl http://localhost:8080/health
```

## How It Works

### Order Flow

1. POST `/orders` → Order Service validates and saves to Orders DB
2. Order gets published to Kafka CDC (simulated with Go channels)
3. Gateway routes to one of three publishers (round-robin)
4. Publisher sends to mock Exchange
5. Exchange waits 2 seconds, then fills the order
6. Exchange emits `ORDER_FILLED` event to CDC
7. Stream Consumer picks it up and updates Positions DB

### Pricing Flow

1. Client connects to `/pricing/ws`
2. Sends subscription with `user_id` and `symbols`
3. Pricing Service simulates price updates every 2 seconds
4. Updates streamed back via WebSocket

## Distributed Tracing

This project uses OpenTelemetry with Jaeger. Every request creates a trace showing the full flow across services.

**View traces:**
1. Open `http://localhost:16686`
2. Select service: `robinhood-distributed-systems`
3. Click "Find Traces"
4. Click any trace to see the span tree

Or use the helper script:
```bash
./scripts/visualize.sh
```

**What you'll see:**
- HTTP request spans
- Database operations
- Kafka publish/consume
- Exchange interactions
- Service-to-service calls

All with timing and context. Super useful for debugging.

## Project Structure

```
.
├── main.go                 # Entry point, sets up all services
├── models/                 # Order, Position, Price, Event models
├── db/                     # In-memory DBs (sharded by user/exchange)
├── services/               # Business logic
│   ├── order/             # Order creation and validation
│   ├── gateway/           # Routes orders to publishers
│   ├── publisher/         # Connects to exchanges
│   ├── exchange/          # Mock exchanges
│   ├── pricing/           # WebSocket price service
│   └── stream/            # Kafka CDC consumer
├── handlers/               # HTTP handlers
├── kafka/                  # CDC simulation (Go channels)
└── tracing/                # OpenTelemetry setup
```

## Available Commands

```bash
make start          # Start everything
make stop           # Stop everything
make status         # Check what's running
make logs           # View all logs
make demo-trace     # Create test order
make build          # Build binary
make clean          # Clean up everything
```

See `Makefile` for more options.

## Important Notes

- **In-memory storage**: All data is lost on restart. This is an MVP.
- **Simulated Kafka**: Uses Go channels, not real Kafka. Replace with actual Kafka for production.
- **Mock exchanges**: Simulate execution with a 2-second delay. Real exchanges would have their own APIs.
- **Price simulation**: Random fluctuations for demo purposes.

## Documentation

- **[QUICK_START.md](./QUICK_START.md)** - Even faster getting started guide
- **[RUNNING.md](./RUNNING.md)** - Detailed running instructions
- **[TRACING.md](./TRACING.md)** - Deep dive on distributed tracing
- **[SYSTEM_DESIGN.md](./SYSTEM_DESIGN.md)** - Full architecture docs

## Default Symbols

The pricing service comes pre-configured with:
- AAPL (Apple)
- GOOGL (Google)
- MSFT (Microsoft)
- TSLA (Tesla)

Prices are randomly generated with small fluctuations.

## Production Considerations

This is an MVP. For production you'd want to:

- Replace in-memory DBs with MySQL/PostgreSQL
- Use real Kafka instead of channel simulation
- Add authentication/authorization
- Implement proper error handling and retries
- Add rate limiting
- Set up monitoring and alerting
- Write tests
- Add API documentation (OpenAPI/Swagger)

See [PRODUCTION_READINESS.md](./PRODUCTION_READINESS.md) for a detailed checklist.

## Troubleshooting

**Application won't start:**
- Check if port 8080 is already in use
- Make sure Jaeger is running: `docker ps | grep jaeger`
- Check logs: `make logs` or `tail -f logs/app.log`

**No traces showing in Jaeger:**
- Verify Jaeger is running: `make status`
- Check that the app is actually running: `make status`
- Try creating an order: `make demo-trace`
- Make sure you selected the right service in Jaeger UI

**Can't connect to WebSocket:**
- Verify the app is running: `curl http://localhost:8080/health`
- Check that you're using `ws://` not `http://`
- Make sure you send the initial subscription message after connecting

## License

This is a demonstration project for educational purposes.
