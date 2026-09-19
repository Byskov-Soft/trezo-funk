# Function :: Internal

**Internal functions** can only be called by other functions or processes using internal keys.

**Security:** Blocks JWT authentication - only accepts `INTERNAL_KEY` header.

**Note:** See details about calling internal functions on the [Function-to-Function Execution](07-function-to-function-exe.md) page.

## How to Call (from a function)

- **Endpoint:** `POST /api/funk/{function-name}`
  - Use `SRV_PROTOCOL` and `SRV_PORT` to construct the URL
- **Authentication:** `INTERNAL_KEY` header required (or `Authorization: Bearer <internal-key>`)
  - Get value from server provided `SRV_INTERNAL_KEY` variable
- **Request Body:** JSON with `{"data": {...}}` wrapper

## Internal Type Behavior

- Internal functions work like **default functions** in terms of execution model.
- The only difference is authentication check: if called without `INTERNAL_KEY` header, returns 401 Unauthorized.
- If called from another function or process with valid `INTERNAL_KEY`, executes normally.

## Function Variables

- Provide metadata and implementation specific variables at deployment time (add to `env` in the payload). These are stored in the database along with the function binary.
- At execution all variables, including server variables (see below) will be passed to the function as **environment variables**.

### Metadata Variables

- **META_TYPE=internal**
  - Required
  - Identifies the function as internal-only

### Server Variables

Server automatically injects `SRV_*` prefixed variables at execution time (not stored in database):

- `SRV_JSON_OUT`: Path where function must write JSON output (required) - read this to know where to write your response
- `SRV_INTERNAL_KEY`: 64-char hex key for calling other functions - use in `INTERNAL_KEY` header when calling functions
- `SRV_USER_ID`: User ID (tenant ID) - **not available** for internal functions (they use INTERNAL_KEY, not JWT)
- `SRV_PROTOCOL`: Server protocol (http/https) - use with `SRV_PORT` to build server URLs
- `SRV_PORT`: Server port (default 8080) - use with `SRV_PROTOCOL` to build server URLs
- `SRV_FILES_DIR`: Shared files directory (default `/files`) - persist lasting files with `POST /api/files` and `tenant_id` (see [Upload and Download](04-function-upload-download.md))

### Constructing Server URLs

Processes can construct server URLs for function-to-function calls using `SRV_PROTOCOL` and `SRV_PORT`.

Example: `${SRV_PROTOCOL}://localhost:${SRV_PORT}`


**Note:** The host is always "localhost" for function-to-function calls since functions run in the same container/process as the server.

## Execution Flow

- Input JSON is written to a temp file, path passed as first command-line argument.
- Function reads input file, processes data, writes JSON output to `SRV_JSON_OUT`.
- Authentication check happens before execution - if no `INTERNAL_KEY` provided, request is rejected.

![Function Internal Execution Flow](diagrams/function-internal.svg)

