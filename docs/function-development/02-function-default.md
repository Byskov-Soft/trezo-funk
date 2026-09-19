# Function :: Default

**Default functions** are regular on-demand functions that execute when called via HTTP endpoint.

## How to Call

**Endpoint:** `POST /api/funk/{function-name}`

**Authentication:** JWT token required in `Authorization: Bearer <token>` header

**Request Body:** JSON with `{"data": {...}}` wrapper

## Function Variables

- Provide metadata and implementation specific variables at deployment time (add to `env` in the payload). These are stored in the database along with the function binary.
- At execution all variables, including server variables (see below) will be passed to the function as **environment variables**.

### Metadata Variables

- **META_TYPE=default**
  - Required
  - Identifies the function type as a "default" type

### Server Variables

Server automatically injects `SRV_*` prefixed variables at execution time (not stored in database):

- `SRV_JSON_OUT`: Path where function must write JSON output (required) - read this to know where to write your response
- `SRV_INTERNAL_KEY`: 64-char hex key for calling other functions - use in `INTERNAL_KEY` header when calling functions
- `SRV_USER_ID`: User ID (tenant ID) from JWT authentication - available when function is called with JWT token
- `SRV_PROTOCOL`: Server protocol (http/https) - use with `SRV_PORT` to build server URLs
- `SRV_PORT`: Server port (default 8080) - use with `SRV_PROTOCOL` to build server URLs
- `SRV_FILES_DIR`: Shared files directory (default `/files`) - persist lasting files with `POST /api/files` (see [Upload and Download](04-function-upload-download.md))

### Constructing Server URLs

Processes can construct server URLs for function-to-function calls using `SRV_PROTOCOL` and `SRV_PORT`.

Example: `${SRV_PROTOCOL}://localhost:${SRV_PORT}`

**Note:** The host is always "localhost" for function-to-function calls since functions run in the same container/process as the server.

## Execution Flow

- Input JSON is written to a temp file, path passed as first command-line argument.
  - **Note:** Only the content of the `data` field from the request body is written to the file. The `data` wrapper itself is removed.
- Function reads input file, processes data, writes JSON output to `SRV_JSON_OUT`.
- Server validates output and returns JSON response to client.

![Function Default Execution Flow](diagrams/function-default.svg)
