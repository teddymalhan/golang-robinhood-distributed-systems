# Running the Distributed System

This guide explains how to run the entire distributed system with Jaeger tracing visualization using industry-standard practices.

## Quick Start

### Option 1: Using Make (Recommended)

```bash
# Start everything
make start

# Stop everything
make stop

# Check status
make status

# View logs
make logs

# Generate demo traces
make demo-trace
```

### Option 2: Using Run Script

```bash
# Start everything
./scripts/run.sh start

# Stop everything
./scripts/run.sh stop

# Check status
./scripts/run.sh status

# View logs
./scripts/run.sh logs
```

### Option 3: Manual Start

```bash
# Start Jaeger
docker-compose up -d

# Start application
go run main.go
```

## Services

### Jaeger (Distributed Tracing)
- **UI**: http://localhost:16686
- **OTLP HTTP**: localhost:4318
- **OTLP gRPC**: localhost:4317

### Application
- **API**: http://localhost:8080
- **Health Check**: http://localhost:8080/health

## Available Make Commands

Run `make help` to see all available commands:

```bash
make help              # Show all available commands
make start             # Start all services
make stop              # Stop all services
make restart           # Restart all services
make status            # Check service status
make logs              # View all logs
make jaeger-start      # Start Jaeger only
make jaeger-stop       # Stop Jaeger only
make jaeger-logs       # View Jaeger logs
make app-start         # Start application only
make app-stop          # Stop application only
make app-logs          # View application logs
make build             # Build the application
make clean             # Clean up all artifacts
make health-check      # Check application health
make demo-trace        # Generate demo traces
```

## Visualization

### Automated Visualization

```bash
# Open Jaeger UI and show helpful links
./scripts/visualize.sh
```

### Manual Steps

1. **Start services**:
   ```bash
   make start
   ```

2. **Open Jaeger UI**:
   - Navigate to http://localhost:16686
   - Select service: `robinhood-distributed-systems`
   - Click "Find Traces"

3. **Generate traces**:
   ```bash
   # Using the demo script
   ./scripts/demo.sh

   # Or manually
   curl -X POST http://localhost:8080/orders \
     -H "Content-Type: application/json" \
     -d '{
       "user_id": "user123",
       "symbol": "AAPL",
       "order_type": "MARKET",
       "quantity": 100,
       "price": 150.0
     }'
   ```

4. **View traces**:
   - Click on any trace in Jaeger UI
   - Explore the span tree
   - Check timing and attributes

## Understanding Traces

### Trace Flow

When you create an order, the trace shows:

1. **HTTP Request** → `order_handler.CreateOrder`
2. **Order Service** → `order_service.CreateOrder`
   - Database operations
   - Kafka event publishing
   - Gateway routing
   - Order mapping
3. **Gateway** → `gateway.RouteOrder`
4. **Publisher** → `publisher.PublishOrder`
5. **Exchange** → `exchange.SubmitOrder`
   - Async order execution
6. **Kafka CDC** → `kafka.Publish`
7. **Stream Consumer** → `stream_consumer.processEvent`
   - Position updates

### Span Attributes

Each span includes:
- `order_id`: Order identifier
- `user_id`: User identifier
- `symbol`: Trading symbol
- `exchange_order_id`: Exchange order ID
- `publisher_id`: Publisher identifier
- `exchange_name`: Exchange name
- `event_type`: Event type (for Kafka events)
- `error`: Error messages (if any)

### Error Tracking

- Failed operations are highlighted in red
- Error messages are included in span attributes
- Stack traces available for debugging

## Troubleshooting

### Services Not Starting

1. **Check Docker**:
   ```bash
   docker ps
   docker-compose ps
   ```

2. **Check Port Availability**:
   ```bash
   # Check if ports are in use
   lsof -i :8080
   lsof -i :16686
   ```

3. **View Logs**:
   ```bash
   make logs
   # or
   docker-compose logs jaeger
   tail -f logs/app.log
   ```

### No Traces Appearing

1. **Verify Jaeger is running**:
   ```bash
   curl http://localhost:16686
   ```

2. **Check application logs**:
   ```bash
   make app-logs
   ```

3. **Verify OTLP endpoint**:
   - Default: `localhost:4318`
   - Check `JAEGER_ENDPOINT` environment variable

### Traces Not Connected

- Ensure context is passed through all service calls
- Check that Kafka events propagate trace context
- Verify OpenTelemetry is properly initialized

## Industry Best Practices

This setup follows industry standards:

1. **OpenTelemetry**: Industry-standard observability framework
2. **OTLP Protocol**: Standard protocol for telemetry data
3. **Jaeger**: Popular open-source tracing backend
4. **Docker Compose**: Standard container orchestration
5. **Makefile**: Common build automation tool
6. **Health Checks**: Standard service monitoring
7. **Logging**: Structured logging with log files
8. **Graceful Shutdown**: Proper service lifecycle management

## Configuration

### Environment Variables

- `PORT`: Application port (default: 8080)
- `JAEGER_ENDPOINT`: Jaeger OTLP endpoint (default: localhost:4318)

### Custom Configuration

Edit `docker-compose.yml` for Jaeger configuration or `main.go` for application settings.

## Next Steps

1. **Explore Traces**: Use Jaeger UI to understand service interactions
2. **Monitor Performance**: Check span durations to identify bottlenecks
3. **Debug Issues**: Use trace attributes to debug problems
4. **Add More Instrumentation**: Add custom spans for specific operations

## Additional Resources

- [TRACING.md](./TRACING.md) - Detailed tracing documentation
- [SYSTEM_DESIGN.md](./SYSTEM_DESIGN.md) - System architecture
- [README.md](./README.md) - Project overview

