# Function Repository Structure Guide

This guide explains how to structure a repository containing multiple function binaries for trezo-funk, and how Go's build system handles shared code.

## What is trezo-funk?

**trezo-funk** is a serverless function execution framework that allows you to deploy and execute Go function binaries via HTTP API endpoints. You build Go binaries locally, deploy them through the API, and then invoke them on-demand.

### API Endpoints

#### `POST /api/deploy`

Deploy or update a function. Uses `multipart/form-data` content type.

**Required Fields:**

- `name` (string): Function name (1-255 characters, required)
- `file` (binary): Compiled Go binary file (required, non-empty)

**Optional Fields:**

- `description` (string): Function description
- `env` (JSON string): Environment variables as a JSON object, e.g., `{"KEY1":"value1","KEY2":"value2"}`

**Request Example:**

```bash
curl -X POST "http://localhost:8080/api/deploy" \
  -H "Authorization: Bearer your-api-key" \
  -F "name=hello-world" \
  -F "description=My hello world function" \
  -F "file=@bin/hello-world" \
  -F 'env={"ENV":"production","LOG_LEVEL":"info"}'
```

**Response (201 Created for new, 200 OK for update):**

```json
{
  "id": 1,
  "name": "hello-world",
  "description": "My hello world function",
  "created_at": "2025-01-15T10:30:00Z",
  "updated_at": "2025-01-15T10:30:00Z",
  "is_update": false
}
```

**Error Responses:**

- `400 Bad Request`: Invalid request (missing fields, validation errors)
- `401 Unauthorized`: Missing or invalid API key
- `500 Internal Server Error`: Database or server errors

#### `POST /api/funk/{function-name}`

Execute a deployed function. The request payload is function-specific, but must include a `data` field.

**Required:**

- URL parameter: `function-name` (the name used during deployment)
- Request body: JSON object with a `data` field containing the function input

**Request Example:**

```bash
curl -X POST "http://localhost:8080/api/funk/hello-world" \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{"data": {"name": "Alice", "age": 30}}'
```

**Response (200 OK):**
The function's JSON output (function-specific format).

**Error Responses:**

- `400 Bad Request`: Invalid JSON or missing `data` field
- `401 Unauthorized`: Missing or invalid API key
- `404 Not Found`: Function does not exist
- `408 Request Timeout`: Function execution exceeded the maximum allowed time (see `FUNCTION_EXECUTION_TIMEOUT` server configuration)
- `500 Internal Server Error`: Function execution failed or output was not valid JSON

**Client-Side Timeout Configuration:**

When calling the `/api/funk/{function-name}` endpoint, configure your HTTP client timeout to match or slightly exceed the server's `FUNCTION_EXECUTION_TIMEOUT` setting (default: 30 seconds). This prevents premature client-side timeouts.

**Example (Go):**

```go
import (
    "net/http"
    "time"
)

client := &http.Client{
    Timeout: 35 * time.Second, // Slightly longer than server timeout
}
```

**Example (Python):**

```python
import requests

response = requests.post(
    url,
    json={"data": {...}},
    headers={"Authorization": f"Bearer {api_key}"},
    timeout=35  # seconds, slightly longer than server timeout
)
```

**Example (curl):**

```bash
# curl uses --max-time flag (in seconds)
curl --max-time 35 -X POST "http://localhost:8080/api/funk/hello-world" \
  -H "Authorization: Bearer your-api-key" \
  -H "Content-Type: application/json" \
  -d '{"data": {"name": "Alice"}}'
```

**Note:** If your server is configured with `FUNCTION_EXECUTION_TIMEOUT=5m`, set your client timeout to `5m` or `6m` to allow for network overhead.

#### `DELETE /api/funk/{function-name}`

Delete a deployed function.

**Required:**

- URL parameter: `function-name` (the name used during deployment)

**Request Example:**

```bash
curl -X DELETE "http://localhost:8080/api/funk/hello-world" \
  -H "Authorization: Bearer your-api-key"
```

**Response (200 OK):**
Empty response body. The endpoint is idempotent (returns 200 even if function doesn't exist).

**Error Responses:**

- `401 Unauthorized`: Missing or invalid API key
- `500 Internal Server Error`: Database errors

#### `GET /health`

Health check endpoint. No authentication required.

**Response (200 OK):**

```json
{
  "status": "healthy",
  "database": "connected"
}
```

### Authentication

All API endpoints (except `/health`) require API key authentication via the `Authorization` header:

```
Authorization: Bearer your-api-key-here
```

The API key must be at least 32 characters. Generate one with:

```bash
openssl rand -hex 32
```

### Why This Matters for Function Repositories

When creating a repository for multiple trezo-funk functions:

- **Each function is a separate binary**: You'll build multiple `main` packages, each producing its own executable
- **Functions are stateless**: Each execution is independent; no shared state between invocations
- **Environment variables are per-function**: Configured at deployment time via the `env` field, not build time
- **Cross-compilation**: You may need to build for Linux even if developing on other platforms
- **No external dependencies at runtime**: Binaries must be self-contained (static linking)

This guide helps you structure a monorepo to efficiently build, test, and deploy multiple functions to trezo-funk while sharing common code and utilities.

## Understanding trezo-funk Function Requirements

Functions deployed to trezo-funk must:

1. Be standalone Go binaries (compiled executables)
2. Accept a JSON file path as the first command-line argument (`os.Args[1]`) containing the input data
3. Read environment variables from the process environment (`os.Environ()`)
4. Write valid JSON output to the file specified in the `SRV_JSON_OUT` environment variable

### Function Execution Contract

When trezo-funk executes your function, it:

1. **Passes input data**: The input JSON is written to a temporary file, and the file path is passed as the first command-line argument (`os.Args[1]`)
2. **Sets environment variables**:
   - `SRV_JSON_OUT`: The path where your function must write its JSON output
   - `SRV_INTERNAL_KEY`: A cryptographically secure 64-character hex key automatically injected for function-to-function calls (available to all functions)
   - `SRV_PROTOCOL`: Server protocol (currently "http", will support "https" when SSL is added)
   - `SRV_PORT`: Server listening port (from `SERVER_PORT` config, default 8080)
   - Any custom environment variables configured during deployment
3. **Expects output**: Your function must write valid JSON to the file specified in `SRV_JSON_OUT`
4. **Validates output**: The runner validates that the output file contains valid JSON

**Important**: Your function **must** write to the file specified in `SRV_JSON_OUT`. Writing to stdout will not work - the runner reads the output from the `SRV_JSON_OUT` file.

**Note**: When making function-to-function calls, use the `INTERNAL_KEY` HTTP header (not `SRV_INTERNAL_KEY`). The `SRV_` prefix is only for environment variable names to distinguish server-provided variables.

## Recommended Repository Structure

Here's a suggested structure for a monorepo containing multiple functions:

```
my-functions/
├── go.mod                   # Shared module for all functions
├── go.sum
├── README.md
├── Makefile                 # Build automation (optional)
├── Taskfile.yml             # Alternative to Makefile
│
├── internal/                # Shared code (not importable by external projects)
│   ├── common/
│   │   ├── json.go          # JSON parsing utilities
│   │   ├── validation.go    # Input validation helpers
│   │   └── errors.go        # Error handling utilities
│   ├── logger/
│   │   └── logger.go        # Shared logging utilities
│   └── types/
│       └── request.go       # Shared type definitions
│
├── functions/               # Individual function implementations
│   ├── hello-world/
│   │   ├── main.go          # Function entry point
│   │   └── handler.go       # Function-specific logic
│   │
│   ├── data-processor/
│   │   ├── main.go
│   │   ├── processor.go
│   │   └── transformer.go
│   │
│   └── api-caller/
│       ├── main.go
│       └── client.go
│
├── scripts/
│   ├── build-all.sh         # Build all functions
│   ├── deploy.sh            # Deploy a function to trezo-funk
│   └── test.sh              # Run tests
│
├── .env                     # Environment variables (gitignored)
├── .env.example             # Example environment variables
│
└── bin/                     # Build output directory (gitignored)
    ├── hello-world
    ├── data-processor
    └── api-caller
```

## How Go Builds Work

### 1. Package Imports

Go uses package imports to include code. When you build a binary:

- **All imported packages are included** in the final binary
- **Unused code is eliminated** by the Go linker (dead code elimination)
- **Shared packages are compiled once** and linked into each binary

### 2. Build Tags for Conditional Compilation

You can use build tags to conditionally include/exclude code:

```go
// +build feature1

package common

// This code only compiles when building with: go build -tags feature1
```

### 3. Build Constraints

You can also use file-level build constraints:

```go
//go:build linux && amd64
// +build linux,amd64

package main
```

## Sharing Code Between Functions

### Internal Packages (Recommended)

Use `internal/` directory for all shared code. Code in `internal/` cannot be imported by external projects, keeping your code private:

```go
// internal/common/json.go
package common

import "encoding/json"

func ReadInputFile(path string) (map[string]interface{}, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, err
    }

    var result map[string]interface{}
    if err := json.Unmarshal(data, &result); err != nil {
        return nil, err
    }

    return result, nil
}
```

```go
// functions/hello-world/main.go
package main

import (
    "encoding/json"
    "fmt"
    "os"

    "my-functions/internal/common"
)

func main() {
    if len(os.Args) < 2 {
        fmt.Fprintf(os.Stderr, "Usage: %s <json-file>\n", os.Args[0])
        os.Exit(1)
    }

    input, err := common.ReadInputFile(os.Args[1])
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        os.Exit(1)
    }

    output := map[string]interface{}{
        "message": "Hello, " + input["name"].(string),
        "status": "success",
    }

    json.NewEncoder(os.Stdout).Encode(output)
}
```

### Build Tags for Feature Flags

Use build tags to include/exclude features per function:

```go
// internal/features/advanced.go
// +build advanced

package features

func AdvancedProcessing() {
    // Only included when building with: go build -tags advanced
}
```

## Building Functions

### Individual Function Build

```bash
# Build a single function
go build -o bin/hello-world ./functions/hello-world

# With build tags
go build -tags advanced -o bin/hello-world ./functions/hello-world

# Cross-compile for Linux (if deploying to Linux server)
# Use CGO_ENABLED=0 to create statically linked binaries that work in Alpine containers
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/hello-world ./functions/hello-world
```

### Build All Functions

Create a script or Makefile:

```bash
#!/bin/bash
# scripts/build-all.sh

set -e

FUNCTIONS_DIR="functions"
OUTPUT_DIR="bin"
TMP_DIR="tmp"

mkdir -p "$OUTPUT_DIR"
mkdir -p "$TMP_DIR"

BUILD_DATE=$(date +%Y%m%d-%H%M%S)

for func_dir in "$FUNCTIONS_DIR"/*/; do
    func_name=$(basename "$func_dir")
    echo "Building $func_name..."

    # Build the function
    go build -o "$OUTPUT_DIR/$func_name" "$func_dir"

    # Remove old timestamp files with deploy dates (if they exist)
    rm -f "$TMP_DIR/$func_name"-*-*

    # Create new build timestamp file
    touch "$TMP_DIR/$func_name-$BUILD_DATE"
done

echo "All functions built successfully!"
```

### Using Makefile

```makefile
# Makefile

FUNCTIONS := $(wildcard functions/*)
BINARIES := $(patsubst functions/%,bin/%,$(FUNCTIONS))

.PHONY: all clean build

all: build

build: $(BINARIES)

bin/%: functions/%/*.go
	@mkdir -p bin
	go build -o $@ ./functions/$*

clean:
	rm -rf bin/

# Build for Linux (statically linked for Alpine compatibility)
build-linux:
	@mkdir -p bin
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/hello-world ./functions/hello-world
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/data-processor ./functions/data-processor
```

## Deployment Workflow

### 1. Build Function

```bash
# Build for Linux (typical for server deployment)
# Use CGO_ENABLED=0 to create statically linked binaries that work in Alpine containers
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/hello-world ./functions/hello-world
```

### 2. Deploy to trezo-funk

**Important**: Never hardcode API keys in scripts. Always use environment variables from `.env` files or exported variables.

```bash
# scripts/deploy.sh
#!/bin/bash

# Load environment variables from .env file if it exists
if [ -f .env ]; then
    export $(cat .env | grep -v '^#' | xargs)
fi

FUNCTION_NAME=$1
TREZO_FUNK_URL="${TREZO_FUNK_URL:-http://localhost:8080}"
FUNCTIONS_DIR="functions"
BIN_DIR="bin"

# Check if API_KEY is set
if [ -z "$API_KEY" ]; then
    echo "Error: API_KEY not set"
    echo "Set it in .env file or export it: export API_KEY=your-api-key"
    exit 1
fi

# Function to deploy a single function
deploy_function() {
    local func_name=$1
    local binary_path="$BIN_DIR/$func_name"

    if [ ! -f "$binary_path" ]; then
        echo "Error: Binary not found at $binary_path"
        echo "Build it first with: go build -o $binary_path ./$FUNCTIONS_DIR/$func_name"
        return 1
    fi

    echo "Deploying $func_name..."
    curl -X POST "$TREZO_FUNK_URL/api/deploy" \
        -H "Authorization: Bearer $API_KEY" \
        -F "name=$func_name" \
        -F "description=Deployed from monorepo" \
        -F "file=@$binary_path" \
        -F 'env={"ENV":"production"}' \
        -w "\nHTTP Status: %{http_code}\n"

    return $?
}

# Handle "ALL" argument
if [ "$FUNCTION_NAME" = "ALL" ]; then
    if [ ! -d "$FUNCTIONS_DIR" ]; then
        echo "Error: Functions directory not found: $FUNCTIONS_DIR"
        exit 1
    fi

    echo "Deploying all functions..."
    failed=0

    for func_dir in "$FUNCTIONS_DIR"/*/; do
        if [ -d "$func_dir" ]; then
            func_name=$(basename "$func_dir")
            if ! deploy_function "$func_name"; then
                echo "Failed to deploy $func_name"
                failed=$((failed + 1))
            fi
            echo ""
        fi
    done

    if [ $failed -eq 0 ]; then
        echo "All functions deployed successfully!"
        exit 0
    else
        echo "Deployment completed with $failed error(s)"
        exit 1
    fi
fi

# Deploy single function
if [ -z "$FUNCTION_NAME" ]; then
    echo "Usage: $0 <function-name|ALL>"
    echo "  Deploy a single function: $0 hello-world"
    echo "  Deploy all functions: $0 ALL"
    exit 1
fi

deploy_function "$FUNCTION_NAME"
```

**Using the deploy script:**

```bash
# Option 1: Use .env file (recommended)
# Create .env file with:
# API_KEY=your-api-key-here
# TREZO_FUNK_URL=http://localhost:8080

# Deploy a single function
./scripts/deploy.sh hello-world

# Deploy all functions
./scripts/deploy.sh ALL

# Option 2: Export before running
export API_KEY=your-api-key-here
export TREZO_FUNK_URL=http://localhost:8080
./scripts/deploy.sh hello-world
./scripts/deploy.sh ALL
```

**Example .env file:**

```bash
# .env.example
API_KEY=your-api-key-here
TREZO_FUNK_URL=http://localhost:8080
```

### 3. Prevent Deploying Unchanged Functions

To avoid unnecessary deployments, track build and deployment timestamps using files in the `tmp/` directory. The build script creates timestamp files, and the deploy script checks them before deploying.

**How it works:**

- **On build**: Creates `tmp/<function>-<build-date>` and removes old `tmp/<function>-<build-date>-<deploy-date>` files
- **On deploy**: Checks if `tmp/<function>-<build-date>-<deploy-date>` exists (already deployed), otherwise renames `tmp/<function>-<build-date>` to `tmp/<function>-<build-date>-<deploy-date>` after successful deployment

**Updated build script:**

```bash
#!/bin/bash
# scripts/build-all.sh

set -e

FUNCTIONS_DIR="functions"
OUTPUT_DIR="bin"
TMP_DIR="tmp"

mkdir -p "$OUTPUT_DIR"
mkdir -p "$TMP_DIR"

BUILD_DATE=$(date +%Y%m%d-%H%M%S)

for func_dir in "$FUNCTIONS_DIR"/*/; do
    func_name=$(basename "$func_dir")
    echo "Building $func_name..."

    # Build the function
    go build -o "$OUTPUT_DIR/$func_name" "$func_dir"

    # Remove old timestamp files with deploy dates (if they exist)
    rm -f "$TMP_DIR/$func_name"-*-*

    # Create new build timestamp file
    touch "$TMP_DIR/$func_name-$BUILD_DATE"
done

echo "All functions built successfully!"
```

**Updated deploy script:**

```bash
# scripts/deploy.sh
#!/bin/bash

# Load environment variables from .env file if it exists
if [ -f .env ]; then
    export $(cat .env | grep -v '^#' | xargs)
fi

FUNCTION_NAME=$1
FORCE_DEPLOY=false
if [ "$2" = "--force" ]; then
    FORCE_DEPLOY=true
fi

FUNCTIONS_DIR="functions"
BIN_DIR="bin"
TMP_DIR="tmp"
TREZO_FUNK_URL="${TREZO_FUNK_URL:-http://localhost:8080}"

# Check if API_KEY is set
if [ -z "$API_KEY" ]; then
    echo "Error: API_KEY not set"
    exit 1
fi

# Create tmp directory if it doesn't exist
mkdir -p "$TMP_DIR"

# Function to deploy a single function
deploy_function() {
    local func_name=$1
    local binary_path="$BIN_DIR/$func_name"

    # Check if binary exists
    if [ ! -f "$binary_path" ]; then
        echo "Error: Binary not found at $binary_path"
        echo "Build it first with: go build -o $binary_path ./$FUNCTIONS_DIR/$func_name"
        return 1
    fi

    # Find build timestamp file (format: <function>-<build-date>)
    BUILD_FILE=$(ls -1 "$TMP_DIR/$func_name"-* 2>/dev/null | grep -v -- "-.*-" | head -1)

    if [ -z "$BUILD_FILE" ]; then
        echo "Error: No build timestamp found for $func_name"
        echo "Build the function first: ./scripts/build-all.sh"
        return 1
    fi

    # Extract build date from filename
    BUILD_DATE=$(basename "$BUILD_FILE" | sed "s/^$func_name-//")

    # Check if already deployed (file with deploy date exists for this build)
    DEPLOYED_FILES=$(ls -1 "$TMP_DIR/$func_name-$BUILD_DATE"-* 2>/dev/null | grep -- "-.*-" || true)
    if [ "$FORCE_DEPLOY" != "true" ] && [ -n "$DEPLOYED_FILES" ]; then
        DEPLOYED_FILE=$(echo "$DEPLOYED_FILES" | head -1)
        DEPLOY_DATE=$(basename "$DEPLOYED_FILE" | sed "s/^$func_name-$BUILD_DATE-//")
        echo "Function $func_name (build $BUILD_DATE) was already deployed on $DEPLOY_DATE."
        echo "Skipping deployment. Use --force to deploy anyway."
        return 0
    fi

    # Deploy function
    echo "Deploying $func_name (build $BUILD_DATE)..."
    HTTP_CODE=$(curl -X POST "$TREZO_FUNK_URL/api/deploy" \
        -H "Authorization: Bearer $API_KEY" \
        -F "name=$func_name" \
        -F "description=Deployed from monorepo" \
        -F "file=@$binary_path" \
        -F 'env={"ENV":"production"}' \
        -w "%{http_code}" \
        -s -o /dev/null)

    echo "HTTP Status: $HTTP_CODE"

    # Check if deployment was successful (HTTP 200 or 201)
    local deploy_status=1
    if [ "$HTTP_CODE" -ge 200 ] && [ "$HTTP_CODE" -lt 300 ]; then
        deploy_status=0
    fi

    # Rename build file to include deploy date on success
    if [ $deploy_status -eq 0 ]; then
        DEPLOY_DATE=$(date +%Y%m%d-%H%M%S)
        mv "$BUILD_FILE" "$TMP_DIR/$func_name-$BUILD_DATE-$DEPLOY_DATE"
        echo "Deployment successful. Timestamp updated."
    else
        echo "Deployment failed."
    fi

    return $deploy_status
}

# Handle "ALL" argument
if [ "$FUNCTION_NAME" = "ALL" ]; then
    if [ ! -d "$FUNCTIONS_DIR" ]; then
        echo "Error: Functions directory not found: $FUNCTIONS_DIR"
        exit 1
    fi

    echo "Deploying all functions..."
    failed=0
    skipped=0
    deployed=0

    for func_dir in "$FUNCTIONS_DIR"/*/; do
        if [ -d "$func_dir" ]; then
            func_name=$(basename "$func_dir")
            result=$(deploy_function "$func_name" 2>&1)
            echo "$result"

            # Check result
            if echo "$result" | grep -q "Skipping\|already been deployed"; then
                skipped=$((skipped + 1))
            elif echo "$result" | grep -q "Deployment successful"; then
                deployed=$((deployed + 1))
            elif [ $? -ne 0 ]; then
                failed=$((failed + 1))
            fi
            echo ""
        fi
    done

    echo "Deployment summary:"
    echo "  Deployed: $deployed"
    echo "  Skipped (already deployed): $skipped"
    echo "  Failed: $failed"

    exit $([ $failed -eq 0 ] && echo 0 || echo 1)
fi

# Deploy single function
if [ -z "$FUNCTION_NAME" ]; then
    echo "Usage: $0 <function-name|ALL> [--force]"
    echo "  Deploy a single function: $0 hello-world"
    echo "  Deploy all functions: $0 ALL"
    echo "  Force deploy (ignore timestamps): $0 hello-world --force"
    exit 1
fi

deploy_function "$FUNCTION_NAME"
```

**Add to `.gitignore`:**

```
tmp/
```

**Add to `.gitignore`:**

```
.build-timestamps/
```

**Benefits:**

- Prevents accidental deployments of unchanged functions
- Saves time and bandwidth
- Helps track which functions have been built
- Works with both approaches (JSON file or timestamp files)
- Supports deploying all functions at once with `ALL` argument
- Provides deployment summary when deploying all functions

**Usage Examples:**

```bash
# Deploy a single function
./scripts/deploy.sh hello-world

# Deploy all functions
./scripts/deploy.sh ALL

# Force deploy a single function (ignore timestamps)
./scripts/deploy.sh hello-world --force

# Force deploy all functions
./scripts/deploy.sh ALL --force
```

The scripts above already include `--force` flag support and handle the `ALL` argument for batch deployments.

## Example: Complete Function with Shared Code

### Shared Utilities

```go
// internal/common/trezo.go
package common

import (
    "encoding/json"
    "fmt"
    "os"
)

// ReadInput reads and parses the JSON input file
func ReadInput(path string) (map[string]interface{}, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, fmt.Errorf("failed to read input file: %w", err)
    }

    var result map[string]interface{}
    if err := json.Unmarshal(data, &result); err != nil {
        return nil, fmt.Errorf("failed to parse JSON: %w", err)
    }

    return result, nil
}

// WriteOutput writes JSON output to the file specified in SRV_JSON_OUT environment variable
func WriteOutput(data interface{}) error {
    jsonOutPath := os.Getenv("SRV_JSON_OUT")
    if jsonOutPath == "" {
        return fmt.Errorf("SRV_JSON_OUT environment variable is not set")
    }

    outputJSON, err := json.Marshal(data)
    if err != nil {
        return fmt.Errorf("failed to marshal output: %w", err)
    }

    return os.WriteFile(jsonOutPath, outputJSON, 0644)
}

// GetEnvVar retrieves an environment variable with optional default
func GetEnvVar(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}
```

### Function Implementation

```go
// functions/hello-world/main.go
package main

import (
    "fmt"
    "os"

    "my-functions/internal/common"
)

func main() {
    if len(os.Args) < 2 {
        fmt.Fprintf(os.Stderr, "Usage: %s <json-file-path>\n", os.Args[0])
        os.Exit(1)
    }

    // Read input using shared utility
    input, err := common.ReadInput(os.Args[1])
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        os.Exit(1)
    }

    // Get name from input or environment
    name := "World"
    if n, ok := input["name"].(string); ok {
        name = n
    } else {
        name = common.GetEnvVar("DEFAULT_NAME", "World")
    }

    // Prepare output
    output := map[string]interface{}{
        "message": fmt.Sprintf("Hello, %s!", name),
        "input":   input,
        "status":  "success",
    }

    // Write output using shared utility
    if err := common.WriteOutput(output); err != nil {
        fmt.Fprintf(os.Stderr, "Error writing output: %v\n", err)
        os.Exit(1)
    }
}
```

## Key Points About Go Builds

1. **Dead Code Elimination**: Go's linker removes unused code, so including shared packages doesn't bloat binaries unnecessarily.

2. **Static Linking**: By default, Go binaries are statically linked (except for CGO). Each binary is self-contained.

3. **Build Tags**: Use build tags to conditionally compile code:

   ```bash
   go build -tags debug,feature1 ./functions/hello-world
   ```

4. **Cross-Compilation**: Easy cross-compilation:

   ```bash
   GOOS=linux GOARCH=amd64 go build ./functions/hello-world
   ```

5. **Module System**: All functions in the same repo share the same `go.mod`, making dependency management simple.

## Testing Shared Code

```go
// internal/common/json_test.go
package common

import (
    "os"
    "testing"
)

func TestReadInput(t *testing.T) {
    // Create temporary JSON file
    tmpfile, err := os.CreateTemp("", "test-*.json")
    if err != nil {
        t.Fatal(err)
    }
    defer os.Remove(tmpfile.Name())

    tmpfile.WriteString(`{"name": "test"}`)
    tmpfile.Close()

    result, err := ReadInput(tmpfile.Name())
    if err != nil {
        t.Fatalf("ReadInput failed: %v", err)
    }

    if result["name"] != "test" {
        t.Errorf("Expected name='test', got %v", result["name"])
    }
}
```

## Best Practices

1. **Use `internal/` for all shared code**: Prevents external imports while allowing internal reuse. Never use `pkg/` if you don't want external projects to import your code.

2. **Keep functions independent**: Each function should work standalone, even if it uses shared utilities.

3. **Version dependencies**: Use `go.mod` to pin dependency versions across all functions.

4. **Build scripts**: Automate building and deployment to reduce errors.

5. **CI/CD**: Build all functions in CI to catch issues early.

6. **Binary size**: Monitor binary sizes; shared code is included per-binary, but dead code elimination helps.

7. **API keys and secrets**: Never hardcode API keys in scripts or code. Always use environment variables from `.env` files or exported variables. Add `.env` to `.gitignore`.

## Summary

- **Single repo, multiple binaries**: Each function is a separate `main` package that builds to its own binary.
- **Shared code**: Use `internal/` directory for all reusable code. Code in `internal/` cannot be imported by external projects.
- **Go includes what's imported**: Only code that's actually imported gets compiled into each binary.
- **Dead code elimination**: Unused functions/types are removed by the linker.
- **Build tags**: Use for conditional compilation when needed.
- **Security**: Never hardcode API keys. Always use environment variables from `.env` files or exported variables.

This structure allows you to maintain multiple functions in one repository while sharing common code efficiently, with all code kept private to your repository.
