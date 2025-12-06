# Deploy and Manage Functions

## Deployment

Deploy functions using `POST /api/deploy` with `multipart/form-data`:

**Required fields:**

- `name`: Function name (1-255 characters)
- `file`: Compiled binary file

**Optional fields:**

- `description`: Function description
- `env`: JSON object with environment variables, e.g., `{"KEY1":"value1","KEY2":"value2"}`

**Response (201 Created for new, 200 OK for update):**

```json
{
  "id": 1,
  "name": "my-function",
  "description": "Function description",
  "created_at": "2025-01-15T10:30:00Z",
  "updated_at": "2025-01-15T10:30:00Z",
  "is_update": false
}
```

Deploying a function with the same name updates the existing function, replacing its binary and environment variables.

## Function Types

### Regular Functions

Regular functions execute on-demand when called via `POST /api/funk/{function-name}`. They run to completion and return a response.

See [FUNCTION_DETAILS.md](FUNCTION_DETAILS.md) for details on payload handling and function-to-function calls.

### Long-Running Processes

Processes are functions marked with `PROCESS=true` in their environment variables during deployment. They:

- Start automatically when deployed
- Run continuously until stopped
- Can be managed via process lifecycle endpoints
- Are automatically started and restarted by the scheduler if enabled (runs every 30 seconds, up to retry limit)

See [PROCESS_DETAILS.md](PROCESS_DETAILS.md) for details on process configuration, invoking functions, and lifecycle behavior.

### Internal Functions

Internal functions are marked with `INTERNAL=true` or `INTERNAL=1` in their environment variables. They:

- Can only be called by other functions using the `INTERNAL_KEY` header
- Cannot be called by end users with JWT tokens (returns 401 Unauthorized)
- Provide security isolation for infrastructure and backend services

All functions automatically receive an `INTERNAL_KEY` environment variable when executing, which can be used to call other functions (including internal ones). Internal keys are validated against a locked key pool and are only valid while the function is running.

See [FUNCTION_DETAILS.md](FUNCTION_DETAILS.md) for details on invoking other functions and using internal functions.

## Process Lifecycle Management

### Start Process

`POST /api/process/{function-name}/start`

Manually starts a process, bypassing the scheduler's restart limit. Only applicable to functions deployed with `PROCESS=true`.

**Response:**

```json
{
  "name": "my-process",
  "running": true,
  "enabled": true,
  "restart_count": 0
}
```

### Stop Process

`POST /api/process/{function-name}/stop`

Stops a running process. The process will be automatically restarted on the next scheduler tick (every 30 seconds) if it's still enabled. To keep it stopped, disable it first using the disable endpoint.

**Response:**

```json
{
  "name": "my-process",
  "running": false,
  "enabled": true,
  "restart_count": 0
}
```

### Enable Process

`POST /api/process/{function-name}/enable`

Enables a disabled process, bringing it back under scheduler management. The scheduler will automatically start the process if it's stopped, and restart it if it crashes (up to the retry limit). This is the only way to bring a disabled process back to running.

**Response:**

```json
{
  "name": "my-process",
  "running": false,
  "enabled": true,
  "restart_count": 0
}
```

### Disable Process

`POST /api/process/{function-name}/disable`

Disables a process, preventing the scheduler from automatically restarting it. The scheduler runs every 30 seconds and will not restart disabled processes. The process continues running if already started, but won't restart after crashes or when stopped.

**Response:**

```json
{
  "name": "my-process",
  "running": true,
  "enabled": false,
  "restart_count": 0
}
```

### Check Status

`GET /api/status`

Returns an overview of all deployed functions and their process status.

**Response:**

```json
{
  "functions": [
    {
      "name": "regular-function",
      "is_process": false
    },
    {
      "name": "my-process",
      "is_process": true,
      "process_status": {
        "enabled": true,
        "running": true,
        "restart_count": 2
      }
    }
  ]
}
```

## Deletion

`DELETE /api/resource/{name}/delete`

Deletes a function or process. If the resource is a running process, it will be stopped before deletion.

**Response:**

```json
{
  "message": "resource deleted successfully"
}
```

## Authentication

All endpoints mentioned in this document require authentication via the `Authorization: Bearer <api-key>` header. The API key is configured server-side.
