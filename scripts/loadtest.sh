#!/bin/bash
# Load Testing Script for Robinhood Distributed Systems MVP
# Industry-standard load testing using K6

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
BASE_URL="${BASE_URL:-http://localhost:8080}"
LOADTEST_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)/loadtest"

# Check if K6 is installed
check_k6() {
    if ! command -v k6 > /dev/null; then
        echo -e "${RED}❌ K6 is not installed.${NC}"
        echo ""
        echo "Please install K6:"
        echo "  macOS:   brew install k6"
        echo "  Linux:   See https://k6.io/docs/getting-started/installation/"
        echo "  Windows: choco install k6"
        echo ""
        echo "Or run: make install-k6"
        exit 1
    fi
    echo -e "${GREEN}✅ K6 found: $(k6 version)${NC}"
}

# Check if application is running
check_app() {
    echo -e "${BLUE}🔍 Checking application health...${NC}"
    if curl -s -f "${BASE_URL}/health" > /dev/null; then
        echo -e "${GREEN}✅ Application is healthy at ${BASE_URL}${NC}"
    else
        echo -e "${RED}❌ Application is not responding at ${BASE_URL}${NC}"
        echo ""
        echo "Please start the application first:"
        echo "  make start"
        echo "  or"
        echo "  go run main.go"
        exit 1
    fi
}

# Run a specific test
run_test() {
    local test_name=$1
    local test_file=$2
    
    echo ""
    echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
    echo -e "${YELLOW}Running: ${test_name}${NC}"
    echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
    echo ""
    
    if [ ! -f "${test_file}" ]; then
        echo -e "${RED}❌ Test file not found: ${test_file}${NC}"
        exit 1
    fi
    
    BASE_URL="${BASE_URL}" k6 run "${test_file}"
    
    if [ $? -eq 0 ]; then
        echo ""
        echo -e "${GREEN}✅ ${test_name} completed successfully${NC}"
    else
        echo ""
        echo -e "${RED}❌ ${test_name} failed${NC}"
        exit 1
    fi
}

# Main menu
show_menu() {
    echo ""
    echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
    echo -e "${YELLOW}Load Testing Menu${NC}"
    echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
    echo ""
    echo "1) Smoke Test    - Quick validation (1-2 VUs, ~2 min)"
    echo "2) Load Test     - Normal expected load (10-20 VUs, ~8 min)"
    echo "3) Stress Test   - Find breaking point (10-200 VUs, ~16 min)"
    echo "4) Spike Test    - Sudden traffic bursts (10-150 VUs, ~4 min)"
    echo "5) Volume Test   - Sustained high volume (30 VUs, ~11 min)"
    echo "6) Production    - Realistic user behavior (~25 min, full day sim)"
    echo "7) Run All       - Execute all tests in sequence"
    echo "8) Exit"
    echo ""
    read -p "Select an option [1-8]: " choice
}

# Main execution
main() {
    echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
    echo -e "${YELLOW}Robinhood Distributed Systems - Load Testing${NC}"
    echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
    echo ""
    
    check_k6
    check_app
    
    if [ $# -eq 0 ]; then
        # Interactive mode
        while true; do
            show_menu
            case $choice in
                1)
                    run_test "Smoke Test" "${LOADTEST_DIR}/smoke_test.js"
                    ;;
                2)
                    run_test "Load Test" "${LOADTEST_DIR}/load_test.js"
                    ;;
                3)
                    run_test "Stress Test" "${LOADTEST_DIR}/stress_test.js"
                    ;;
                4)
                    run_test "Spike Test" "${LOADTEST_DIR}/spike_test.js"
                    ;;
                5)
                    run_test "Volume Test" "${LOADTEST_DIR}/volume_test.js"
                    ;;
                6)
                    run_test "Production Test" "${LOADTEST_DIR}/production_test.js"
                    ;;
                7)
                    echo ""
                    echo -e "${YELLOW}Running all load tests in sequence...${NC}"
                    echo ""
                    run_test "Smoke Test" "${LOADTEST_DIR}/smoke_test.js"
                    run_test "Load Test" "${LOADTEST_DIR}/load_test.js"
                    run_test "Stress Test" "${LOADTEST_DIR}/stress_test.js"
                    run_test "Spike Test" "${LOADTEST_DIR}/spike_test.js"
                    echo ""
                    echo -e "${GREEN}✅ All load tests completed!${NC}"
                    ;;
                8)
                    echo "Exiting..."
                    exit 0
                    ;;
                *)
                    echo -e "${RED}Invalid option. Please select 1-8.${NC}"
                    ;;
            esac
        done
    else
        # Command-line mode
        case $1 in
            smoke)
                run_test "Smoke Test" "${LOADTEST_DIR}/smoke_test.js"
                ;;
            load)
                run_test "Load Test" "${LOADTEST_DIR}/load_test.js"
                ;;
            stress)
                run_test "Stress Test" "${LOADTEST_DIR}/stress_test.js"
                ;;
            spike)
                run_test "Spike Test" "${LOADTEST_DIR}/spike_test.js"
                ;;
            volume)
                run_test "Volume Test" "${LOADTEST_DIR}/volume_test.js"
                ;;
            production)
                run_test "Production Test" "${LOADTEST_DIR}/production_test.js"
                ;;
            all)
                echo ""
                echo -e "${YELLOW}Running all load tests in sequence...${NC}"
                echo ""
                run_test "Smoke Test" "${LOADTEST_DIR}/smoke_test.js"
                run_test "Load Test" "${LOADTEST_DIR}/load_test.js"
                run_test "Stress Test" "${LOADTEST_DIR}/stress_test.js"
                run_test "Spike Test" "${LOADTEST_DIR}/spike_test.js"
                echo ""
                echo -e "${GREEN}✅ All load tests completed!${NC}"
                ;;
            *)
                echo "Usage: $0 [smoke|load|stress|spike|volume|production|all]"
                echo "   or: $0 (interactive mode)"
                exit 1
                ;;
        esac
    fi
}

main "$@"

