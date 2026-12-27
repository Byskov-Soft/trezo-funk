# Process

**Process functions** are long-running processes that start automatically on deployment and run continuously.

**Processes cannot be called directly** via HTTP endpoint.

## Auto-Run and Restarts

**Auto-start:** Processes start automatically when deployed.

**Scheduler:** Checks process health every 30 seconds.

**Auto-restart:** If process crashes (PID not found), scheduler restarts it automatically.

**Restart limit:** Controlled by `MAX_PROCESS_TRY` server config (default: 10).

**After limit:** Process is disabled and no longer monitored.

## Process Variables

- Provide metadata and implementation specific variables at deployment time (add to `env` in the payload). These are stored in the database along with the process binary.
- At execution all variables, including server variables (see below) will be passed to the process as **environment variables**.

### Metadata Variables

- **META_TYPE=process**
  - Required
  - Identifies the binary as a process

### Server Variables

Server automatically injects `SRV_*` prefixed variables at execution time (not stored in database):

- `SRV_INTERNAL_KEY`: 64-char hex key for calling other functions - use in `INTERNAL_KEY` header when calling functions
- `SRV_USER_ID`: User ID (tenant ID) - **not available** for processes (they don't run in user context)
- `SRV_PROTOCOL`: Server protocol (http/https) - use with `SRV_PORT` to build server URLs
- `SRV_PORT`: Server port (default 8080) - use with `SRV_PROTOCOL` to build server URLs
- `SRV_FILES_DIR`: Shared files directory (default `/files`) - persist lasting files with `POST /api/files` and `tenant_id` (see [Upload and Download](04-function-upload-download.md))

### Constructing Server URLs

Processes can construct server URLs for function-to-function calls using `SRV_PROTOCOL` and `SRV_PORT`.

Example: `${SRV_PROTOCOL}://localhost:${SRV_PORT}`

**Note:** The host is always "localhost" for function-to-function calls since processes run in the same container/process as the server.

## Lifecycle Management

They run continuously and receive configuration through environment variables.

**Lifecycle management:**

- `POST /api/process/{name}/stop`: Stop a running process
  - **Important:** The scheduler will restart the process on the next tick
  - **Response:** `{"name": "...", "running": false, "enabled": true, "restart_count": 0}`
- `POST /api/process/{name}/start`: Manually start a process
  - **Important:** You cannot start a stopped process that is also disabled
  - **Response:** `{"name": "...", "running": true, "enabled": true, "restart_count": 0}`
- `POST /api/process/{name}/enable`: Enable process (allows scheduler to manage it)
  - **Important:** Enabling a process will not start it
  - **Response:** `{"name": "...", "running": false, "enabled": true, "restart_count": 0}`
- `POST /api/process/{name}/disable`: Disable process (prevents scheduler from managing it)
  - **Important:** Disabling a process will not stop it
  - **Response:** `{"name": "...", "running": true, "enabled": false, "restart_count": 0}`

![Process Execution Flow](diagrams/process.svg)

