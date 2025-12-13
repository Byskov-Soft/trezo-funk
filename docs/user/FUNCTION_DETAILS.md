# Function Details

This document explains how functions handle payloads and interact with other functions in trezo-funk.

## Payload Handling

### Input Payload

When a function is invoked, trezo-funk passes the input data as JSON through a temporary file. The file path is provided as the first command-line argument to your function.

**Input JSON Structure:**

Clients are expected to send data in this structure:

```json
{
  "data": {
    ...your actual payload data here
  }
}
```

Only the value of the `data` field is written to the file. For example, if a client sends `{"data": {"user_id": "123"}}`, the file will contain `{"user_id": "123"}`. Your function should parse the JSON file directly — there is no `data` wrapper in the file.

### Output Payload

Your function must write its response as valid JSON to the file specified in the `SRV_JSON_OUT` environment variable. The output can be any valid JSON structure — there are no required fields or specific format constraints.

**Output JSON Structure:**

You have complete freedom in your output structure. Common patterns include:

- **Simple response:**

  ```json
  {
    "status": "success",
    "message": "Operation completed"
  }
  ```

- **Data response:**

  ```json
  {
    "result": {
      "processed": 42,
      "errors": 0
    }
  }
  ```

- **Error response:**
  ```json
  {
    "error": "Invalid input",
    "details": "The user_id field is required"
  }
  ```

**Important:** Your function must write to the file specified in `SRV_JSON_OUT`. Writing to stdout or stderr will not work — the runner only reads from the `SRV_JSON_OUT` file.

## Invoking Other Functions

Functions can call other functions by making HTTP requests to the trezo-funk API. This enables building complex workflows and service compositions.

### Authentication

When a function calls another function, it must use the `SRV_INTERNAL_KEY` environment variable for authentication. This key is automatically provided to all functions at execution time and is valid only while the function is running.

**Important:** The HTTP header name is `INTERNAL_KEY` (not `SRV_INTERNAL_KEY`). The `SRV_` prefix is only for environment variable names to distinguish server-provided variables.

**Request Headers:**

```
Content-Type: application/json
INTERNAL_KEY: <value from SRV_INTERNAL_KEY environment variable>
```

Alternatively, you can use the `Authorization: Bearer <SRV_INTERNAL_KEY>` header format.

### Request Format

**Endpoint:** `POST /api/funk/{function-name}`

**Request Body:**

The request body must be JSON with a `data` field containing the payload:

```json
{
  "data": {
    ...payload for the target function
  }
}
```

### Invoke and Forget Pattern (Recommended)

Prefer "invoke and forget" when calling other functions: make the HTTP request, don't wait for the response, and continue independently. This decouples functions, improves performance, and increases resilience. Use for background processing, notifications, logging, and any scenario where you don't need the return value.

If you need a response, consider that it increases execution time and requires robust error handling. Evaluate if the workflow can be redesigned to avoid this dependency.

### Internal Functions

Mark functions as internal (`INTERNAL=true` during deployment) when they should only be called by other functions, not end users. Internal functions provide security isolation, cannot be called with JWT tokens, and clearly separate infrastructure/backend services from user-facing functions. Use for utilities, background processing, data pipelines, and infrastructure services.

## Best Practices

1. **Parse the JSON file directly** — the file contains your payload data without any wrapper (trezo-funk extracts the `data` field before writing to the file)
2. **Always write valid JSON** to the `SRV_JSON_OUT` file for your output
3. **Use invoke-and-forget** for function-to-function calls when possible
4. **Create internal functions** for infrastructure and backend services
5. **Handle errors gracefully** when invoking other functions — don't let their failures break your function
6. **Never expose `SRV_INTERNAL_KEY`** in your function's output — it's sensitive and only for function-to-function authentication

## Server-Provided Environment Variables

The server automatically provides the following environment variables to all functions:

- `SRV_JSON_OUT` - Path to the output file where your function must write its JSON response
- `SRV_INTERNAL_KEY` - Cryptographically secure key for function-to-function authentication (valid only while the function is running)
- `SRV_PROTOCOL` - Server protocol (currently "http", will support "https" when SSL is added)
- `SRV_PORT` - Server listening port (from `SERVER_PORT` config, default 8080)

### Constructing Server URLs

Functions can construct server URLs for function-to-function calls using `SRV_PROTOCOL` and `SRV_PORT`:

**Go Example:**

```go
protocol := os.Getenv("SRV_PROTOCOL")
port := os.Getenv("SRV_PORT")
serverURL := fmt.Sprintf("%s://localhost:%s", protocol, port)
```

**JavaScript/Node.js Example:**

```javascript
const protocol = process.env.SRV_PROTOCOL;
const port = process.env.SRV_PORT;
const serverURL = `${protocol}://localhost:${port}`;
```

**Note:** The host is always "localhost" for function-to-function calls since functions run in the same container/process as the server.
