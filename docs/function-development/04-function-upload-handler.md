# Function :: Upload Handler

**Upload handler functions** handle file uploads at the fixed `/api/upload` endpoint.

This is how uploads work:

- The server receives the file and stores it in an internally managed directory
- The handler function will receive the path to the file as argument and is expected to read and process it.

**Note:** Handler functions should process the file contents right away, as files will be deleted from the system after a few minutes. Although it is a planned feature *trezo-funk* does support permanent file storage at this moment.

## How to Call

**Endpoint:** `POST /api/upload` (fixed URL, not function name)

**Authentication:** JWT token required in `Authorization: Bearer <token>` header

**Request Format:** `multipart/form-data`

**Required Fields:**

- `handler`: Name of the upload handler function
  - Obviously a handler function with the correct name must be deployed beforehand
- `file`: File to upload

## Function Variables

- Provide metadata and implementation specific variables at deployment time (add to `env` in the payload). These are stored in the database along with the function binary.
- At execution all variables, including server variables (see below) will be passed to the function as **environment variables**.

### Metadata Variables

- **META_TYPE=upload-handler**
  - Required
  - Identifies the function as an upload handler
- **META_RUN_METHOD=sync|async**
  - Defaults to "sync"
  - Tells the server whether or not it should wait the function to finish

### Server Variables

Server automatically injects `SRV_*` prefixed variables at execution time (not stored in database):

- `SRV_JSON_OUT`: Path where handler must write JSON output (required for sync mode) - read this to know where to write your response
- `SRV_INTERNAL_KEY`: 64-char hex key for calling other functions - use in `INTERNAL_KEY` header when calling functions
- `SRV_USER_ID`: User ID (tenant ID) from JWT authentication - available since upload endpoint requires JWT token
- `SRV_PROTOCOL`: Server protocol (http/https) - use with `SRV_PORT` to build server URLs
- `SRV_PORT`: Server port (default 8080) - use with `SRV_PROTOCOL` to build server URLs

### Constructing Server URLs

Processes can construct server URLs for function-to-function calls using `SRV_PROTOCOL` and `SRV_PORT`.

Example: `${SRV_PROTOCOL}://localhost:${SRV_PORT}`

**Note:** The host is always "localhost" for function-to-function calls since functions run in the same container/process as the server.

## Execution Flow

- File is saved to `/<server-path>/uploads` directory with original filename.
- File path is passed as first command-line argument to handler.
- Handler reads file, processes it. Then…
  - if **sync mode** is used write JSON output to `SRV_JSON_OUT`. Server validates output and returns JSON response to client.
  - if **async mode** is used, do nothing. The server will run the function in the background and produce a generic success response for the request caller.

![Function Upload Handler Execution Flow](diagrams/function-upload-handler.svg)

