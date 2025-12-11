#!/bin/bash

# test-unit.sh - Run unit tests
# This script runs unit tests that don't require a database or containers
# Only runs tests named TestUnit*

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

# Main execution
main() {
    # Check for optional test name argument
    TEST_NAME="${1:-}"
    
    echo -e "${BLUE}Running unit tests...${NC}"
    if [ -n "$TEST_NAME" ]; then
        echo -e "${YELLOW}Running single unit test: $TEST_NAME${NC}"
    else
        echo -e "${YELLOW}Running all unit tests (TestUnit*)${NC}"
    fi
    echo ""
    
    # Set environment variables for tests (if needed)
    export DISABLE_AUTH=true
    
    # Run Go tests (excluding e2e-tests directory)
    cd "$PROJECT_ROOT"
    PACKAGES=$(go list ./... | grep -v /e2e-tests)
    if [ -n "$TEST_NAME" ]; then
        # Run specific test (must match TestUnit* pattern)
        if go test $PACKAGES -run "^TestUnit${TEST_NAME}$" -v; then
            echo ""
            echo -e "${GREEN}✓ Test TestUnit${TEST_NAME} passed${NC}"
        else
            echo ""
            echo -e "${RED}✗ Test TestUnit${TEST_NAME} failed${NC}"
            exit 1
        fi
    else
        # Run all unit tests (TestUnit*)
        if go test $PACKAGES -run "^TestUnit" -v; then
            echo ""
            echo -e "${GREEN}✓ All unit tests passed${NC}"
        else
            echo ""
            echo -e "${RED}✗ Unit tests failed${NC}"
            exit 1
        fi
    fi
}

# Run main function with any arguments
main "$@"

