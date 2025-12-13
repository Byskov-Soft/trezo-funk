# Process Details

This document explains how long-running processes work and interact with functions in trezo-funk.

## Process Characteristics

Processes are functions marked with `PROCESS=true` in their environment variables during deployment. Unlike regular functions:

- **Cannot be called directly** — they start automatically when deployed and run continuously
- **No input payloads** — they receive all configuration and data through environment variables
- **Long-running** — they execute until stopped or the system shuts down, start automatically on server startup, and are restarted by the scheduler if they crash (no PID detected)
- **Managed lifecycle** — can be started, stopped, enabled, and disabled via process management endpoints

**Warning:**

If you deploy a function (not a long-running process) with `PROCESS=true`, the scheduler will automatically restart it every 30 seconds after it exits. This effectively creates a poor man's interval runner, but the interval is fixed at 30 seconds (the scheduler's check interval). For proper long-running processes, your function should run continuously and not exit until stopped.

## Input Configuration

Since processes cannot be invoked with payloads, all input must be provided through environment variables configured during deployment. Set them using the `env` field during deployment; your process reads these values from the environment at runtime.

## Invoking Functions

Processes can call functions via `POST /api/funk/{function-name}` with JSON body `{"data": {...}}` and `INTERNAL_KEY` header (or `Authorization: Bearer <SRV_INTERNAL_KEY>`). All processes automatically receive `SRV_INTERNAL_KEY` (a cryptographically secure key valid only while the process is running).

**Important:** The HTTP header name is `INTERNAL_KEY` (not `SRV_INTERNAL_KEY`). The `SRV_` prefix is only for environment variable names to distinguish server-provided variables.

Since processes are long-running, call-and-wait is acceptable when you need the response. Event listeners should use invoke-and-forget to handle high-frequency events without blocking.

**Note:** Mark functions as internal (`INTERNAL=true`) when they should only be called by processes or other functions, not end users.

## Process Lifecycle

Processes start automatically on deployment and can be managed via lifecycle endpoints (start, stop, enable, disable). The scheduler (if enabled) runs every 30 seconds and restarts enabled processes that have stopped, up to a retry limit. If you deploy a regular function (one that exits) with `PROCESS=true`, it will be restarted every 30 seconds, creating a 30-second interval runner.

## Best Practices

1. **Use environment variables for all configuration** — processes cannot receive input payloads
2. **Use invoke-and-forget for event listeners** — don't block on function responses for high-frequency events
3. **Call-and-wait is acceptable for processes** — unlike regular functions, processes can wait for responses when needed
4. **Create internal functions** for infrastructure services called by processes
5. **Handle errors gracefully** — don't let function failures crash your process
6. **Never expose `SRV_INTERNAL_KEY`** in logs or output
7. **Design for resilience** — handle restarts gracefully and recover from failures

## Server-Provided Environment Variables

The server automatically provides the following environment variables to all processes:

- `SRV_INTERNAL_KEY` - Cryptographically secure key for function-to-function authentication (valid only while the process is running)
- `SRV_PROTOCOL` - Server protocol (currently "http", will support "https" when SSL is added)
- `SRV_PORT` - Server listening port (from `SERVER_PORT` config, default 8080)

### Constructing Server URLs

Processes can construct server URLs for function-to-function calls using `SRV_PROTOCOL` and `SRV_PORT`:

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

**Note:** The host is always "localhost" for function-to-function calls since processes run in the same container/process as the server.
