.PHONY: help start stop restart status logs clean build test services-start services-stop services-logs kafka-start kafka-stop kafka-logs mysql-start mysql-stop mysql-logs jaeger-start jaeger-stop jaeger-logs app-start app-stop app-logs health-check demo-trace loadtest-smoke loadtest-load loadtest-stress loadtest-spike loadtest-volume loadtest-production loadtest-all

# Default values
APP_NAME := robinhood-mvp
APP_PORT := 8080
JAEGER_UI_PORT := 16686
JAEGER_OTLP_PORT := 4318
KAFKA_PORT := 9092
MYSQL_PORT := 3306
ZOOKEEPER_PORT := 2181

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

start: services-start app-start ## Start all services (Kafka, MySQL, Jaeger + Application)
	@echo ""
	@echo "✅ All services started!"
	@echo ""
	@echo "📦 Zookeeper:  localhost:$(ZOOKEEPER_PORT)"
	@echo "📨 Kafka:      localhost:$(KAFKA_PORT)"
	@echo "🗄️  MySQL:      localhost:$(MYSQL_PORT)"
	@echo "📊 Jaeger UI:  http://localhost:$(JAEGER_UI_PORT)"
	@echo "🚀 Application: http://localhost:$(APP_PORT)"
	@echo "❤️  Health Check: http://localhost:$(APP_PORT)/health"
	@echo ""
	@echo "View traces in Jaeger UI after making requests to the application."

stop: services-stop app-stop ## Stop all services
	@echo "✅ All services stopped"

restart: stop start ## Restart all services

status: ## Check status of all services
	@echo "📊 Checking service status..."
	@echo ""
	@echo "Zookeeper:"
	@docker ps --filter "name=zookeeper" --format "  {{.Names}}: {{.Status}}" 2>/dev/null || echo "  Zookeeper: Not running"
	@echo ""
	@echo "Kafka:"
	@docker ps --filter "name=kafka" --format "  {{.Names}}: {{.Status}}" 2>/dev/null || echo "  Kafka: Not running"
	@echo ""
	@echo "MySQL:"
	@docker ps --filter "name=mysql" --format "  {{.Names}}: {{.Status}}" 2>/dev/null || echo "  MySQL: Not running"
	@echo ""
	@echo "Jaeger:"
	@docker ps --filter "name=jaeger" --format "  {{.Names}}: {{.Status}}" 2>/dev/null || echo "  Jaeger: Not running"
	@echo ""
	@echo "Application:"
	@if pgrep -f "$(APP_NAME)" > /dev/null; then \
		echo "  Application: Running (PID: $$(pgrep -f '$(APP_NAME)'))"; \
	else \
		echo "  Application: Not running"; \
	fi
	@echo ""
	@echo "Health Check:"
	@curl -s http://localhost:$(APP_PORT)/health > /dev/null 2>&1 && echo "  ✅ Application is healthy" || echo "  ❌ Application is not responding"

services-start: kafka-start mysql-start jaeger-start ## Start all Docker services (Kafka, MySQL, Jaeger)
	@echo "✅ All Docker services started!"

services-stop: ## Stop all Docker services
	@echo "🛑 Stopping all Docker services..."
	@docker-compose down
	@echo "✅ All Docker services stopped"

services-logs: ## View all Docker service logs
	@docker-compose logs -f

kafka-start: ## Start Kafka (requires Zookeeper)
	@echo "🚀 Starting Zookeeper..."
	@docker-compose up -d zookeeper
	@echo "⏳ Waiting for Zookeeper to be ready..."
	@sleep 5
	@echo "🚀 Starting Kafka..."
	@docker-compose up -d kafka
	@echo "⏳ Waiting for Kafka to be ready..."
	@sleep 10
	@echo "✅ Kafka started at localhost:$(KAFKA_PORT)"

kafka-stop: ## Stop Kafka
	@echo "🛑 Stopping Kafka..."
	@docker-compose stop kafka zookeeper
	@echo "✅ Kafka stopped"

kafka-logs: ## View Kafka logs
	@docker-compose logs -f kafka zookeeper

mysql-start: ## Start MySQL
	@echo "🚀 Starting MySQL..."
	@docker-compose up -d mysql
	@echo "⏳ Waiting for MySQL to be ready..."
	@sleep 10
	@echo "✅ MySQL started at localhost:$(MYSQL_PORT)"

mysql-stop: ## Stop MySQL
	@echo "🛑 Stopping MySQL..."
	@docker-compose stop mysql
	@echo "✅ MySQL stopped"

mysql-logs: ## View MySQL logs
	@docker-compose logs -f mysql

jaeger-start: ## Start Jaeger (distributed tracing)
	@echo "🚀 Starting Jaeger..."
	@docker-compose up -d jaeger
	@echo "⏳ Waiting for Jaeger to be ready..."
	@sleep 3
	@echo "✅ Jaeger started at http://localhost:$(JAEGER_UI_PORT)"

jaeger-stop: ## Stop Jaeger
	@echo "🛑 Stopping Jaeger..."
	@docker-compose stop jaeger
	@echo "✅ Jaeger stopped"

jaeger-logs: ## View Jaeger logs
	@docker-compose logs -f jaeger

app-start: build ## Start the application
	@echo "🚀 Starting application..."
	@if pgrep -f "$(APP_NAME)" > /dev/null; then \
		echo "⚠️  Application is already running"; \
	else \
		nohup ./bin/$(APP_NAME) > logs/app.log 2>&1 & \
		echo $$! > .app.pid; \
		echo "✅ Application started (PID: $$(cat .app.pid))"; \
		echo "📝 Logs: tail -f logs/app.log"; \
	fi

app-stop: ## Stop the application
	@echo "🛑 Stopping application..."
	@if [ -f .app.pid ]; then \
		kill $$(cat .app.pid) 2>/dev/null || true; \
		rm .app.pid; \
		echo "✅ Application stopped"; \
	else \
		pkill -f "$(APP_NAME)" 2>/dev/null && echo "✅ Application stopped" || echo "⚠️  Application was not running"; \
	fi

app-logs: ## View application logs
	@if [ -f logs/app.log ]; then \
		tail -f logs/app.log; \
	else \
		echo "⚠️  No log file found. Start the application first."; \
	fi

build: ## Build the application
	@echo "🔨 Building application..."
	@mkdir -p bin logs
	@go build -o bin/$(APP_NAME) ./main.go
	@echo "✅ Build complete"

clean: stop ## Clean up all services and artifacts
	@echo "🧹 Cleaning up..."
	@rm -rf bin/$(APP_NAME) .app.pid logs/*.log
	@docker-compose down -v
	@echo "✅ Cleanup complete"

health-check: ## Check application health
	@echo "🏥 Health Check:"
	@curl -s http://localhost:$(APP_PORT)/health && echo "" || echo "❌ Application is not responding"

demo-trace: ## Generate a demo trace by creating a test order
	@echo "📝 Creating demo order to generate trace..."
	@curl -X POST http://localhost:$(APP_PORT)/orders \
		-H "Content-Type: application/json" \
		-d '{"user_id":"demo_user","symbol":"AAPL","order_type":"MARKET","quantity":100,"price":150.0}' \
		-s | jq '.' || echo "Order created! Check Jaeger UI for the trace."
	@echo ""
	@echo "✅ Demo order created. View trace in Jaeger: http://localhost:$(JAEGER_UI_PORT)"
	@echo "   Select service: robinhood-distributed-systems"
	@echo "   Click 'Find Traces'"

logs: ## View all logs (Services + Application)
	@echo "📋 Viewing all logs..."
	@echo "Press Ctrl+C to exit"
	@docker-compose logs -f &
	@tail -f logs/app.log 2>/dev/null || echo "⚠️  Application logs not available"

test: ## Run tests
	@echo "🧪 Running tests..."
	@go test ./...

install-deps: ## Install dependencies
	@echo "📦 Installing dependencies..."
	@go mod download
	@go mod tidy
	@echo "✅ Dependencies installed"

install-k6: ## Install K6 load testing tool
	@echo "📦 Installing K6..."
	@if command -v k6 > /dev/null; then \
		echo "✅ K6 is already installed: $$(k6 version)"; \
	else \
		echo "Installing K6..."; \
		if [[ "$$OSTYPE" == "darwin"* ]]; then \
			brew install k6 || echo "⚠️  Please install K6 manually: brew install k6"; \
		elif [[ "$$OSTYPE" == "linux-gnu"* ]]; then \
			echo "Please install K6 manually:"; \
			echo "  sudo gpg -k"; \
			echo "  sudo gpg --no-default-keyring --keyring /usr/share/keyrings/k6-archive-keyring.gpg --keyserver hkp://keyserver.ubuntu.com:80 --recv-keys C5AD17C747E3415A3642D57D77C6C491D6AC1D69"; \
			echo "  echo 'deb [signed-by=/usr/share/keyrings/k6-archive-keyring.gpg] https://dl.k6.io/deb stable main' | sudo tee /etc/apt/sources.list.d/k6.list"; \
			echo "  sudo apt-get update && sudo apt-get install k6"; \
		else \
			echo "⚠️  Please install K6 manually from: https://k6.io/docs/getting-started/installation/"; \
		fi \
	fi

loadtest-smoke: ## Run smoke test (quick validation)
	@echo "🔥 Running smoke test..."
	@if ! command -v k6 > /dev/null; then \
		echo "❌ K6 is not installed. Run 'make install-k6' first."; \
		exit 1; \
	fi
	@k6 run loadtest/smoke_test.js

loadtest-load: ## Run load test (normal expected load)
	@echo "📊 Running load test..."
	@if ! command -v k6 > /dev/null; then \
		echo "❌ K6 is not installed. Run 'make install-k6' first."; \
		exit 1; \
	fi
	@k6 run loadtest/load_test.js

loadtest-stress: ## Run stress test (find breaking point)
	@echo "💪 Running stress test..."
	@if ! command -v k6 > /dev/null; then \
		echo "❌ K6 is not installed. Run 'make install-k6' first."; \
		exit 1; \
	fi
	@k6 run loadtest/stress_test.js

loadtest-spike: ## Run spike test (sudden traffic bursts)
	@echo "⚡ Running spike test..."
	@if ! command -v k6 > /dev/null; then \
		echo "❌ K6 is not installed. Run 'make install-k6' first."; \
		exit 1; \
	fi
	@k6 run loadtest/spike_test.js

loadtest-volume: ## Run volume test (sustained high volume)
	@echo "📈 Running volume test..."
	@if ! command -v k6 > /dev/null; then \
		echo "❌ K6 is not installed. Run 'make install-k6' first."; \
		exit 1; \
	fi
	@k6 run loadtest/volume_test.js

loadtest-production: ## Run production-like test (realistic user behavior patterns)
	@echo "🏭 Running production-like test..."
	@echo "   This simulates realistic user behavior with mixed operations"
	@echo "   Duration: ~25 minutes (simulates a full trading day)"
	@if ! command -v k6 > /dev/null; then \
		echo "❌ K6 is not installed. Run 'make install-k6' first."; \
		exit 1; \
	fi
	@k6 run loadtest/production_test.js

loadtest-all: ## Run all load tests in sequence (smoke → load → stress → spike)
	@echo "🚀 Running all load tests..."
	@if ! command -v k6 > /dev/null; then \
		echo "❌ K6 is not installed. Run 'make install-k6' first."; \
		exit 1; \
	fi
	@echo "1/4 Running smoke test..."
	@k6 run loadtest/smoke_test.js
	@echo ""
	@echo "2/4 Running load test..."
	@k6 run loadtest/load_test.js
	@echo ""
	@echo "3/4 Running stress test..."
	@k6 run loadtest/stress_test.js
	@echo ""
	@echo "4/4 Running spike test..."
	@k6 run loadtest/spike_test.js
	@echo ""
	@echo "✅ All load tests completed!"

