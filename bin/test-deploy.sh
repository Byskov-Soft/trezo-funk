#!/bin/bash

# test-deploy.sh - Test the deploy endpoint
# Usage: test-deploy.sh <name> <vars> <file> [description]
#   name: Function name (required)
#   vars: Environment variables in key:val,key:val format (optional)
#   file: Path to binary file (required)
#   description: Function description (optional)

set -euo pipefail

# Default values
API_URL="${API_URL:-http://localhost:8080/api/deploy}"
DESCRIPTION=""

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Print usage
usage() {
    echo "Usage: $0 <name> <vars> <file> [description]"
    echo ""
    echo "Arguments:"
    echo "  name        Function name (required)"
    echo "  vars        Environment variables in key:val,key:val format (optional)"
    echo "              Example: API_KEY:secret123,DEBUG:true"
    echo "  file        Path to binary file (required)"
    echo "  description Function description (optional)"
    echo ""
    echo "Environment variables:"
    echo "  API_URL     API endpoint URL (default: http://localhost:8080/api/deploy)"
    echo ""
    echo "Examples:"
    echo "  $0 my-function \"API_KEY:secret,DEBUG:true\" /path/to/file.bin"
    echo "  $0 my-function \"\" /path/to/file.bin \"My function description\""
    exit 1
}

# Check arguments
if [ $# -lt 2 ] || [ $# -gt 4 ]; then
    echo -e "${RED}Error: Invalid number of arguments${NC}"
    usage
fi

NAME="$1"
VARS="$2"
FILE="$3"
DESCRIPTION="${4:-}"

# Validate name
if [ -z "$NAME" ]; then
    echo -e "${RED}Error: Function name cannot be empty${NC}"
    usage
fi

# Validate file exists
if [ ! -f "$FILE" ]; then
    echo -e "${RED}Error: File not found: $FILE${NC}"
    exit 1
fi

# Check if file is empty
if [ ! -s "$FILE" ]; then
    echo -e "${RED}Error: File is empty: $FILE${NC}"
    exit 1
fi

# Convert vars from key:val,key:val format to JSON
ENV_JSON="{}"
if [ -n "$VARS" ]; then
    ENV_JSON="{"
    IFS=',' read -ra PAIRS <<< "$VARS"
    FIRST=true
    for PAIR in "${PAIRS[@]}"; do
        if [ -z "$PAIR" ]; then
            continue
        fi
        
        # Split key:value
        KEY="${PAIR%%:*}"
        VAL="${PAIR#*:}"
        
        if [ -z "$KEY" ] || [ -z "$VAL" ]; then
            echo -e "${YELLOW}Warning: Skipping invalid pair: $PAIR${NC}"
            continue
        fi
        
        # Escape quotes in values
        VAL=$(echo "$VAL" | sed 's/"/\\"/g')
        
        if [ "$FIRST" = true ]; then
            ENV_JSON+="\"$KEY\":\"$VAL\""
            FIRST=false
        else
            ENV_JSON+=",\"$KEY\":\"$VAL\""
        fi
    done
    ENV_JSON+="}"
fi

# Build curl command
echo -e "${GREEN}Deploying function: $NAME${NC}"
echo -e "File: $FILE ($(du -h "$FILE" | cut -f1))"
if [ -n "$VARS" ]; then
    echo -e "Environment variables: $VARS"
fi
if [ -n "$DESCRIPTION" ]; then
    echo -e "Description: $DESCRIPTION"
fi
echo ""

# Build curl command using array to properly handle JSON
CURL_ARGS=(
    -X POST
    -F "name=$NAME"
    -F "file=@$FILE"
)

if [ -n "$DESCRIPTION" ]; then
    CURL_ARGS+=(-F "description=$DESCRIPTION")
fi

if [ "$ENV_JSON" != "{}" ]; then
    # Properly quote the JSON string for curl
    CURL_ARGS+=(-F "env=$ENV_JSON")
fi

CURL_ARGS+=(
    -w "\n\nHTTP Status: %{http_code}\n"
    -s
    -S
    "$API_URL"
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
    # Pretty print JSON if jq is available, otherwise just print
    if command -v jq &> /dev/null; then
        echo "$BODY" | jq .
    else
        echo "$BODY"
    fi
    exit 0
else
    echo -e "${RED}✗ Failed${NC}"
    echo ""
    echo "$BODY"
    exit 1
fi

