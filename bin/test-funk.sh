#!/bin/bash

# test-funk.sh - Test the funk execution endpoint
# Usage: test-funk.sh <function-name> <payload>
#   function-name: Name of the function to execute (required)
#   payload: JSON payload for the function (required)
#            If payload starts with @, it's treated as a file path
#            Otherwise, it's treated as a JSON string
#
# Examples:
#   test-funk.sh my-function '{"key": "value"}'
#   test-funk.sh my-function '@/path/to/payload.json'
#   test-funk.sh my-function '"simple string"'
#   test-funk.sh my-function '["array", "of", "values"]'

set -euo pipefail

# Default values
API_URL="${API_URL:-http://localhost:8080}"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Print usage
usage() {
    echo "Usage: $0 <function-name> <payload>"
    echo ""
    echo "Arguments:"
    echo "  function-name  Name of the function to execute (required)"
    echo "  payload        JSON payload for the function (required)"
    echo "                 If payload starts with @, it's treated as a file path"
    echo "                 Otherwise, it's treated as a JSON string"
    echo ""
    echo "Environment variables:"
    echo "  API_URL        API base URL (default: http://localhost:8080)"
    echo ""
    echo "Examples:"
    echo "  $0 my-function '{\"key\": \"value\"}'"
    echo "  $0 my-function '@/path/to/payload.json'"
    echo "  $0 my-function '\"simple string\"'"
    echo "  $0 my-function '[\"array\", \"of\", \"values\"]'"
    echo "  $0 my-function '42'"
    exit 1
}

# Check arguments
if [ $# -ne 2 ]; then
    echo -e "${RED}Error: Invalid number of arguments${NC}"
    usage
fi

FUNCTION_NAME="$1"
PAYLOAD="$2"

# Validate function name
if [ -z "$FUNCTION_NAME" ]; then
    echo -e "${RED}Error: Function name cannot be empty${NC}"
    usage
fi

# Validate payload
if [ -z "$PAYLOAD" ]; then
    echo -e "${RED}Error: Payload cannot be empty${NC}"
    usage
fi

# Determine if payload is a file path or JSON string
DATA_VALUE=""
if [[ "$PAYLOAD" == @* ]]; then
    # File path (remove @ prefix)
    FILE_PATH="${PAYLOAD#@}"
    if [ ! -f "$FILE_PATH" ]; then
        echo -e "${RED}Error: File not found: $FILE_PATH${NC}"
        exit 1
    fi
    # Read file content
    DATA_VALUE=$(cat "$FILE_PATH")
    # Validate JSON if jq is available
    if command -v jq &> /dev/null; then
        if ! echo "$DATA_VALUE" | jq . >/dev/null 2>&1; then
            echo -e "${RED}Error: File does not contain valid JSON: $FILE_PATH${NC}"
            exit 1
        fi
    fi
else
    # JSON string
    DATA_VALUE="$PAYLOAD"
    # Validate JSON if jq is available
    if command -v jq &> /dev/null; then
        if ! echo "$DATA_VALUE" | jq . >/dev/null 2>&1; then
            echo -e "${RED}Error: Payload is not valid JSON${NC}"
            echo -e "${YELLOW}Hint: Make sure to properly quote JSON strings, e.g., '{\"key\": \"value\"}'${NC}"
            exit 1
        fi
    fi
fi

# Build request body JSON with "data" field
# Use jq if available for proper JSON construction, otherwise build manually
if command -v jq &> /dev/null; then
    REQUEST_BODY=$(echo "$DATA_VALUE" | jq -n --slurpfile data <(echo "$DATA_VALUE") '{data: $data[0]}')
else
    # Manual JSON construction - DATA_VALUE is already JSON, so just wrap it
    REQUEST_BODY="{\"data\":$DATA_VALUE}"
fi

# Build API endpoint URL
ENDPOINT_URL="${API_URL}/api/funk/${FUNCTION_NAME}"

# Display request info
echo -e "${GREEN}Executing function: $FUNCTION_NAME${NC}"
echo -e "Endpoint: $ENDPOINT_URL"
echo -e "Payload:"
if command -v jq &> /dev/null; then
    echo "$DATA_VALUE" | jq .
else
    echo "$DATA_VALUE"
fi
echo ""

# Build curl command
CURL_ARGS=(
    -X POST
    -H "Content-Type: application/json"
    -d "$REQUEST_BODY"
    -w "\n\nHTTP Status: %{http_code}\n"
    -s
    -S
    "$ENDPOINT_URL"
)

# Execute curl
echo "Sending request..."
echo ""

RESPONSE=$(curl "${CURL_ARGS[@]}" 2>&1)
HTTP_CODE=$(echo "$RESPONSE" | tail -n 1 | grep -oP '\d{3}' || echo "000")
BODY=$(echo "$RESPONSE" | head -n -1)

# Check HTTP status code
if [ "$HTTP_CODE" -ge 200 ] && [ "$HTTP_CODE" -lt 300 ]; then
    echo -e "${GREEN}✓ Success!${NC}"
    echo ""
    echo "Response:"
    echo "$BODY"
    exit 0
else
    echo -e "${RED}✗ Failed${NC}"
    echo ""
    echo "Response:"
    # Try to pretty print JSON error if jq is available
    if command -v jq &> /dev/null; then
        echo "$BODY" | jq . 2>/dev/null || echo "$BODY"
    else
        echo "$BODY"
    fi
    exit 1
fi

