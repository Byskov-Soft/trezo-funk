#!/bin/bash

# test-integration.sh - Orchestrate integration test environment setup, execution, and teardown
# This script manages the lifecycle of integration tests using docker-compose-test.yml
# Only runs tests named TestInt*

set -euo pipefail

# Get the directory where this script is located
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
COMPOSE_FILE="$PROJECT_ROOT/docker-compose-test.yml"
DB_SERVICE="trezo-funk-postgres-test"
DB_VOLUME="trezo-funk_postgres_test_data"
MAX_WAIT=60  # Maximum seconds to wait for database healthcheck

# Cleanup function
cleanup() {
    local exit_code=$?
    echo ""
    echo -e "${BLUE}Cleaning up test environment...${NC}"
    
    # Stop containers
    if docker-compose -f "$COMPOSE_FILE" ps -q "$DB_SERVICE" > /dev/null 2>&1; then
        docker-compose -f "$COMPOSE_FILE" down
    fi
    
    # Remove test volume (ignore errors if it doesn't exist or is in use)
    # Check first to avoid unnecessary error messages, but always attempt removal
    if docker volume ls -q 2>/dev/null | grep -q "^${DB_VOLUME}$"; then
        echo -e "${YELLOW}Removing test volume: ${DB_VOLUME}${NC}"
    fi
    docker volume rm "$DB_VOLUME" 2>/dev/null || true
    
    if [ $exit_code -eq 0 ]; then
        echo -e "${GREEN}✓ Cleanup complete${NC}"
    else
        echo -e "${RED}✗ Cleanup complete (exit code: $exit_code)${NC}"
    fi
    
    exit $exit_code
}

# Set up trap to ensure cleanup runs on exit
trap cleanup EXIT INT TERM

# Function to wait for database healthcheck
wait_for_db() {
    echo -e "${BLUE}Waiting for database to be ready...${NC}"
    local elapsed=0
    
    while [ $elapsed -lt $MAX_WAIT ]; do
        if docker-compose -f "$COMPOSE_FILE" ps "$DB_SERVICE" | grep -q "healthy"; then
            echo -e "${GREEN}✓ Database is ready${NC}"
            return 0
        fi
        
        sleep 2
        elapsed=$((elapsed + 2))
        echo -e "${YELLOW}Waiting... (${elapsed}s/${MAX_WAIT}s)${NC}"
    done
    
    echo -e "${RED}✗ Database failed to become healthy within ${MAX_WAIT}s${NC}"
    return 1
}

# Main execution
main() {
    # Check for optional test name argument
    TEST_NAME="${1:-}"
    
    echo -e "${BLUE}Starting integration test environment...${NC}"
    if [ -n "$TEST_NAME" ]; then
        echo -e "${YELLOW}Running single integration test: $TEST_NAME${NC}"
    else
        echo -e "${YELLOW}Running all integration tests (TestInt*)${NC}"
    fi
    echo ""
    
    # Step 1: Start test environment
    echo -e "${BLUE}Step 1: Starting test services...${NC}"
    docker-compose -f "$COMPOSE_FILE" up -d "$DB_SERVICE"
    
    # Step 2: Wait for database healthcheck
    echo ""
    if ! wait_for_db; then
        echo -e "${RED}Failed to start database${NC}"
        exit 1
    fi
    
    # Step 3: Run tests
    echo ""
    echo -e "${BLUE}Step 2: Running integration tests...${NC}"
    echo ""
    
    # Set environment variables for tests
    export FUNK_DB_HOST=localhost
    export FUNK_DB_PORT=5555
    export FUNK_DB_USER=test_user
    export FUNK_DB_PASSWORD=test_password
    export FUNK_DB_NAME=test_db
    export DISABLE_AUTH=true
    
    # Run Go tests (excluding api-tests directory)
    cd "$PROJECT_ROOT"
    PACKAGES=$(go list ./... | grep -v /api-tests)
    if [ -n "$TEST_NAME" ]; then
        # Run specific test (must match TestInt* pattern)
        if go test $PACKAGES -run "^TestInt${TEST_NAME}$" -v; then
            echo ""
            echo -e "${GREEN}✓ Test TestInt${TEST_NAME} passed${NC}"
        else
            echo ""
            echo -e "${RED}✗ Test TestInt${TEST_NAME} failed${NC}"
            exit 1
        fi
    else
        # Run all integration tests (TestInt*)
        if go test $PACKAGES -run "^TestInt" -v; then
            echo ""
            echo -e "${GREEN}✓ All integration tests passed${NC}"
        else
            echo ""
            echo -e "${RED}✗ Integration tests failed${NC}"
            exit 1
        fi
    fi
}

# Run main function with any arguments
main "$@"

