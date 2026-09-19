#!/bin/bash

# test-e2e.sh - Orchestrate end-to-end test environment setup, execution, and teardown
# This script manages the lifecycle of e2e tests using docker-compose-test.yml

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
BUILDER_SERVICE="trezo-funk-test-builder"
SERVER_SERVICE="trezo-funk-test-server"
DB_VOLUME="trezo-funk_postgres_test_data"
MAX_WAIT=120  # Maximum seconds to wait for services
SERVER_URL="http://localhost:8081"
HEALTH_ENDPOINT="$SERVER_URL/health"

# Cleanup function
cleanup() {
    local exit_code=$?
    echo ""
    echo -e "${BLUE}Cleaning up test environment...${NC}"
    
    # Stop containers
    if docker-compose -f "$COMPOSE_FILE" ps -q > /dev/null 2>&1; then
        docker-compose -f "$COMPOSE_FILE" down
    fi
    
    # Remove test volume if it exists
    if docker volume ls -q | grep -q "^${DB_VOLUME}$"; then
        echo -e "${YELLOW}Removing test volume: ${DB_VOLUME}${NC}"
        docker volume rm "$DB_VOLUME" > /dev/null 2>&1 || true
    fi
    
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
        if docker-compose -f "$COMPOSE_FILE" ps "$DB_SERVICE" 2>/dev/null | grep -q "healthy"; then
            echo -e "${GREEN}✓ Database is ready${NC}"
            return 0
        fi
        
        sleep 2
        elapsed=$((elapsed + 2))
        if [ $((elapsed % 10)) -eq 0 ]; then
            echo -e "${YELLOW}Waiting for database... (${elapsed}s/${MAX_WAIT}s)${NC}"
        fi
    done
    
    echo -e "${RED}✗ Database failed to become healthy within ${MAX_WAIT}s${NC}"
    return 1
}

# Function to wait for builder to complete
wait_for_builder() {
    echo -e "${BLUE}Waiting for builder to complete...${NC}"
    local elapsed=0
    
    while [ $elapsed -lt $MAX_WAIT ]; do
        # Find container by name (works for both running and exited containers)
        local container_id=$(docker ps -a --filter "name=$BUILDER_SERVICE" --format "{{.ID}}" 2>/dev/null | head -1)
        if [ -n "$container_id" ]; then
            # Check if container has exited
            local status=$(docker inspect -f '{{.State.Status}}' "$container_id" 2>/dev/null)
            if [ "$status" = "exited" ]; then
                # Get exit code
                local exit_code=$(docker inspect -f '{{.State.ExitCode}}' "$container_id" 2>/dev/null)
                if [ "$exit_code" = "0" ]; then
                    echo -e "${GREEN}✓ Builder completed successfully${NC}"
                    return 0
                else
                    echo -e "${RED}✗ Builder failed with exit code $exit_code${NC}"
                    docker-compose -f "$COMPOSE_FILE" logs "$BUILDER_SERVICE"
                    return 1
                fi
            elif [ "$status" = "running" ]; then
                # Builder is still running, continue waiting
                :
            else
                # Unknown status, log it for debugging
                if [ $((elapsed % 10)) -eq 0 ]; then
                    echo -e "${YELLOW}Builder status: $status${NC}"
                fi
            fi
        else
            # Container not found yet, might still be starting
            :
        fi
        
        sleep 2
        elapsed=$((elapsed + 2))
        if [ $((elapsed % 10)) -eq 0 ]; then
            echo -e "${YELLOW}Waiting for builder... (${elapsed}s/${MAX_WAIT}s)${NC}"
        fi
    done
    
    echo -e "${RED}✗ Builder failed to complete within ${MAX_WAIT}s${NC}"
    # Show builder logs for debugging
    docker-compose -f "$COMPOSE_FILE" logs "$BUILDER_SERVICE"
    return 1
}

# Function to wait for server to be ready
wait_for_server() {
    echo -e "${BLUE}Waiting for server to be ready...${NC}"
    local elapsed=0
    
    while [ $elapsed -lt $MAX_WAIT ]; do
        if curl -sf "$HEALTH_ENDPOINT" > /dev/null 2>&1; then
            echo -e "${GREEN}✓ Server is ready${NC}"
            return 0
        fi
        
        sleep 2
        elapsed=$((elapsed + 2))
        if [ $((elapsed % 10)) -eq 0 ]; then
            echo -e "${YELLOW}Waiting for server... (${elapsed}s/${MAX_WAIT}s)${NC}"
        fi
    done
    
    echo -e "${RED}✗ Server failed to become ready within ${MAX_WAIT}s${NC}"
    echo -e "${YELLOW}Server logs:${NC}"
    docker-compose -f "$COMPOSE_FILE" logs "$SERVER_SERVICE" | tail -20
    return 1
}

# Main execution
main() {
    # Parse arguments
    AUTO_FAILURE_GREP=false
    TEST_NAME=""
    
    while [[ $# -gt 0 ]]; do
        case $1 in
            -a)
                AUTO_FAILURE_GREP=true
                shift
                ;;
            *)
                if [ -z "$TEST_NAME" ]; then
                    TEST_NAME="$1"
                fi
                shift
                ;;
        esac
    done
    
    echo -e "${BLUE}Starting E2E test environment...${NC}"
    if [ -n "$TEST_NAME" ]; then
        echo -e "${YELLOW}Running single test: $TEST_NAME${NC}"
    fi
    if [ "$AUTO_FAILURE_GREP" = true ]; then
        echo -e "${YELLOW}Auto failure grepping enabled${NC}"
    fi
    echo ""
    
    # Generate API key for e2e tests (64 characters) - must be done before starting containers
    E2E_API_KEY=$(openssl rand -hex 32)
    export API_KEY="$E2E_API_KEY"
    echo -e "${BLUE}Generated API key for E2E tests${NC}"
    
    # Generate JWT secret for e2e tests (64 characters) - must be done before starting containers
    E2E_JWT_SECRET=$(openssl rand -hex 32)
    export JWT_SECRET="$E2E_JWT_SECRET"
    echo -e "${BLUE}Generated JWT secret for E2E tests${NC}"
    
    # Step 1: Start all services
    echo -e "${BLUE}Step 1: Starting test services...${NC}"
    # Stop server container if it exists to ensure it picks up the new API_KEY
    docker-compose -f "$COMPOSE_FILE" stop "$SERVER_SERVICE" 2>/dev/null || true
    docker-compose -f "$COMPOSE_FILE" rm -f "$SERVER_SERVICE" 2>/dev/null || true
    docker-compose -f "$COMPOSE_FILE" up -d
    
    # Step 2: Wait for database healthcheck
    echo ""
    if ! wait_for_db; then
        echo -e "${RED}Failed to start database${NC}"
        exit 1
    fi
    
    # Step 3: Wait for builder to complete
    echo ""
    if ! wait_for_builder; then
        echo -e "${RED}Failed to build server${NC}"
        exit 1
    fi
    
    # Step 4: Wait for server to be ready
    echo ""
    if ! wait_for_server; then
        echo -e "${RED}Failed to start server${NC}"
        exit 1
    fi
    
    # Step 5: Build test function binaries
    echo ""
    echo -e "${BLUE}Step 2: Building test function binaries...${NC}"
    cd "$PROJECT_ROOT"
    # Build for Linux amd64 (server runs in Alpine container, typically amd64)
    # CGO_ENABLED=0 creates statically linked binaries that work across all Linux distributions
    if CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o e2e-tests/testdata/test-function e2e-tests/testdata/test-function.go; then
        echo -e "${GREEN}✓ Test function binary built${NC}"
    else
        echo -e "${RED}✗ Failed to build test function binary${NC}"
        exit 1
    fi
    
    if CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o e2e-tests/testdata/caller-function e2e-tests/testdata/caller-function.go; then
        echo -e "${GREEN}✓ Caller function binary built${NC}"
    else
        echo -e "${RED}✗ Failed to build caller function binary${NC}"
        exit 1
    fi
    
    if CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o e2e-tests/testdata/process-caller-function e2e-tests/testdata/process-caller-function.go; then
        echo -e "${GREEN}✓ Process caller function binary built${NC}"
    else
        echo -e "${RED}✗ Failed to build process caller function binary${NC}"
        exit 1
    fi
    
    if CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o e2e-tests/testdata/login-function e2e-tests/testdata/login-function.go; then
        echo -e "${GREEN}✓ Login function binary built${NC}"
    else
        echo -e "${RED}✗ Failed to build login function binary${NC}"
        exit 1
    fi
    
    if CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o e2e-tests/testdata/sign-up-function e2e-tests/testdata/sign-up-function.go; then
        echo -e "${GREEN}✓ Sign-up function binary built${NC}"
    else
        echo -e "${RED}✗ Failed to build sign-up function binary${NC}"
        exit 1
    fi

    if CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o e2e-tests/testdata/upload-handler e2e-tests/testdata/upload-handler.go; then
        echo -e "${GREEN}✓ Upload handler binary built${NC}"
    else
        echo -e "${RED}✗ Failed to build upload handler binary${NC}"
        exit 1
    fi
    
    # Step 6: Run e2e tests
    echo ""
    echo -e "${BLUE}Step 3: Running E2E tests...${NC}"
    echo ""
    
    # Set environment variables for tests
    export FUNK_DB_HOST=localhost
    export FUNK_DB_PORT=5555
    export FUNK_DB_USER=test_user
    export FUNK_DB_PASSWORD=test_password
    export FUNK_DB_NAME=test_db
    # API_KEY and JWT_SECRET are already exported above
    export SERVER_URL="$SERVER_URL"
    
    # Run Go e2e tests
    if [ "$AUTO_FAILURE_GREP" = true ]; then
        # Create temp file for test output
        TEST_OUTPUT_FILE="/tmp/trezo-funk-e2e-test-output-$(date +%s).log"
        
        TEST_EXIT_CODE=0
        if [ -n "$TEST_NAME" ]; then
            # Run specific test, redirecting output to file
            TEST_CMD="go test ./e2e-tests -run \"^${TEST_NAME}$\" -v"
            echo -e "${BLUE}Running: $TEST_CMD${NC}"
            if eval "$TEST_CMD" > "$TEST_OUTPUT_FILE" 2>&1; then
                echo ""
                echo -e "${GREEN}✓ Test $TEST_NAME passed${NC}"
            else
                TEST_EXIT_CODE=$?
                echo ""
                echo -e "${RED}✗ Test $TEST_NAME failed${NC}"
            fi
        else
            # Run all tests, redirecting output to file
            if go test ./e2e-tests/... -v > "$TEST_OUTPUT_FILE" 2>&1; then
                echo ""
                echo -e "${GREEN}✓ All E2E tests passed${NC}"
            else
                TEST_EXIT_CODE=$?
                echo ""
                echo -e "${RED}✗ E2E tests failed${NC}"
            fi
        fi
        
        # Display full test output
        echo ""
        echo -e "${BLUE}=== Full Test Output ===${NC}"
        cat "$TEST_OUTPUT_FILE"
        
        # Display failures only
        echo ""
        echo -e "${BLUE}=== Failures Only ===${NC}"
        if grep "FAIL:" "$TEST_OUTPUT_FILE" > /dev/null 2>&1; then
            grep "FAIL:" "$TEST_OUTPUT_FILE"
        else
            echo -e "${GREEN}No failures found${NC}"
        fi
        
        # Exit with test exit code
        if [ $TEST_EXIT_CODE -ne 0 ]; then
            exit $TEST_EXIT_CODE
        fi
    else
        # Run tests normally without redirection
        if [ -n "$TEST_NAME" ]; then
            # Run specific test
            TEST_CMD="go test ./e2e-tests -run \"^${TEST_NAME}$\" -v"
            echo -e "${BLUE}Running: $TEST_CMD${NC}"
            if eval "$TEST_CMD"; then
                echo ""
                echo -e "${GREEN}✓ Test $TEST_NAME passed${NC}"
            else
                echo ""
                echo -e "${RED}✗ Test $TEST_NAME failed${NC}"
                exit 1
            fi
        else
            # Run all tests
            if go test ./e2e-tests/... -v; then
                echo ""
                echo -e "${GREEN}✓ All E2E tests passed${NC}"
            else
                echo ""
                echo -e "${RED}✗ E2E tests failed${NC}"
                exit 1
            fi
        fi
    fi
}

# Run main function with any arguments
main "$@"

