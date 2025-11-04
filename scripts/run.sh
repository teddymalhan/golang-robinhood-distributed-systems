#!/bin/bash

# Industry-standard run script for distributed systems with tracing
# This script provides a clean way to start/stop all services

set -euo pipefail

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
APP_NAME="robinhood-mvp"
APP_PORT="${PORT:-8080}"
JAEGER_UI_PORT="16686"
JAEGER_OTLP_PORT="4318"
LOG_DIR="logs"
PID_FILE=".app.pid"

# Functions
log_info() {
    echo -e "${BLUE}ℹ️  $1${NC}"
}

log_success() {
    echo -e "${GREEN}✅ $1${NC}"
}

log_warning() {
    echo -e "${YELLOW}⚠️  $1${NC}"
}

log_error() {
    echo -e "${RED}❌ $1${NC}"
}

# Create necessary directories
setup_directories() {
    mkdir -p "${LOG_DIR}" bin
}

# Check prerequisites
check_prerequisites() {
    log_info "Checking prerequisites..."
    
    if ! command -v docker &> /dev/null; then
        log_error "Docker is not installed. Please install Docker first."
        exit 1
    fi
    
    if ! command -v go &> /dev/null; then
        log_error "Go is not installed. Please install Go first."
        exit 1
    fi
    
    if ! docker ps &> /dev/null; then
        log_error "Docker daemon is not running. Please start Docker."
        exit 1
    fi
    
    log_success "Prerequisites check passed"
}

# Start Jaeger
start_jaeger() {
    log_info "Starting Jaeger..."
    
    if docker ps --filter "name=jaeger" --format "{{.Names}}" | grep -q jaeger; then
        log_warning "Jaeger is already running"
        return 0
    fi
    
    docker-compose up -d jaeger > /dev/null 2>&1
    log_info "Waiting for Jaeger to be ready..."
    sleep 3
    
    if curl -s http://localhost:${JAEGER_UI_PORT} > /dev/null 2>&1; then
        log_success "Jaeger started successfully"
        echo "   📊 UI: http://localhost:${JAEGER_UI_PORT}"
    else
        log_warning "Jaeger may still be starting up..."
    fi
}

# Stop Jaeger
stop_jaeger() {
    log_info "Stopping Jaeger..."
    docker-compose down > /dev/null 2>&1
    log_success "Jaeger stopped"
}

# Build application
build_app() {
    log_info "Building application..."
    go build -o bin/${APP_NAME} ./main.go
    log_success "Application built successfully"
}

# Start application
start_app() {
    log_info "Starting application..."
    
    if [ -f "${PID_FILE}" ]; then
        PID=$(cat "${PID_FILE}")
        if ps -p "${PID}" > /dev/null 2>&1; then
            log_warning "Application is already running (PID: ${PID})"
            return 0
        else
            rm -f "${PID_FILE}"
        fi
    fi
    
    build_app
    
    nohup ./bin/${APP_NAME} > "${LOG_DIR}/app.log" 2>&1 &
    echo $! > "${PID_FILE}"
    
    log_info "Waiting for application to start..."
    sleep 2
    
    if curl -s http://localhost:${APP_PORT}/health > /dev/null 2>&1; then
        log_success "Application started successfully (PID: $(cat ${PID_FILE}))"
        echo "   🚀 API: http://localhost:${APP_PORT}"
        echo "   ❤️  Health: http://localhost:${APP_PORT}/health"
    else
        log_warning "Application may still be starting up..."
    fi
}

# Stop application
stop_app() {
    log_info "Stopping application..."
    
    if [ -f "${PID_FILE}" ]; then
        PID=$(cat "${PID_FILE}")
        if ps -p "${PID}" > /dev/null 2>&1; then
            kill "${PID}" 2>/dev/null || true
            rm -f "${PID_FILE}"
            log_success "Application stopped"
        else
            rm -f "${PID_FILE}"
            log_warning "Application was not running"
        fi
    else
        if pkill -f "${APP_NAME}" 2>/dev/null; then
            log_success "Application stopped"
        else
            log_warning "Application was not running"
        fi
    fi
}

# Show status
show_status() {
    echo ""
    log_info "Service Status:"
    echo ""
    
    # Jaeger status
    if docker ps --filter "name=jaeger" --format "{{.Names}}" | grep -q jaeger; then
        echo -e "  Jaeger:      ${GREEN}Running${NC} (http://localhost:${JAEGER_UI_PORT})"
    else
        echo -e "  Jaeger:      ${RED}Stopped${NC}"
    fi
    
    # Application status
    if [ -f "${PID_FILE}" ]; then
        PID=$(cat "${PID_FILE}")
        if ps -p "${PID}" > /dev/null 2>&1; then
            echo -e "  Application: ${GREEN}Running${NC} (PID: ${PID}, http://localhost:${APP_PORT})"
        else
            echo -e "  Application: ${RED}Stopped${NC}"
        fi
    else
        echo -e "  Application: ${RED}Stopped${NC}"
    fi
    
    # Health check
    echo ""
    log_info "Health Check:"
    if curl -s http://localhost:${APP_PORT}/health > /dev/null 2>&1; then
        echo -e "  ${GREEN}✅ Application is healthy${NC}"
    else
        echo -e "  ${RED}❌ Application is not responding${NC}"
    fi
    echo ""
}

# Main
main() {
    case "${1:-}" in
        start)
            check_prerequisites
            setup_directories
            start_jaeger
            start_app
            echo ""
            log_success "All services started!"
            echo ""
            echo "📊 Jaeger UI: http://localhost:${JAEGER_UI_PORT}"
            echo "🚀 Application: http://localhost:${APP_PORT}"
            echo "📝 Logs: tail -f ${LOG_DIR}/app.log"
            echo ""
            echo "View traces in Jaeger UI after making requests to the application."
            ;;
        stop)
            stop_app
            stop_jaeger
            log_success "All services stopped"
            ;;
        restart)
            stop_app
            stop_jaeger
            sleep 2
            start_jaeger
            start_app
            log_success "All services restarted"
            ;;
        status)
            show_status
            ;;
        logs)
            if [ -f "${LOG_DIR}/app.log" ]; then
                tail -f "${LOG_DIR}/app.log"
            else
                log_error "No log file found. Start the application first."
                exit 1
            fi
            ;;
        jaeger)
            case "${2:-}" in
                start)
                    check_prerequisites
                    start_jaeger
                    ;;
                stop)
                    stop_jaeger
                    ;;
                logs)
                    docker-compose logs -f jaeger
                    ;;
                *)
                    echo "Usage: $0 jaeger {start|stop|logs}"
                    exit 1
                    ;;
            esac
            ;;
        *)
            echo "Usage: $0 {start|stop|restart|status|logs|jaeger}"
            echo ""
            echo "Commands:"
            echo "  start          Start all services (Jaeger + Application)"
            echo "  stop           Stop all services"
            echo "  restart        Restart all services"
            echo "  status         Show status of all services"
            echo "  logs           View application logs"
            echo "  jaeger start   Start Jaeger only"
            echo "  jaeger stop    Stop Jaeger only"
            echo "  jaeger logs    View Jaeger logs"
            exit 1
            ;;
    esac
}

main "$@"

