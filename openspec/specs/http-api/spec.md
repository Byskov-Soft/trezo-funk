# http-api Specification

## Purpose
TBD - created by archiving change add-golang-skeleton. Update Purpose after archive.
## Requirements
### Requirement: HTTP Server Setup
The application SHALL provide an HTTP server using Chi router.

#### Scenario: Server initialization
- **WHEN** application starts
- **THEN** Chi router instance is created
- **AND** middleware stack is configured (logger, recoverer, request ID)
- **AND** server listens on configured host and port

#### Scenario: Server configuration
- **WHEN** HTTP server is configured
- **THEN** read timeout is set to 15 seconds
- **AND** write timeout is set to 15 seconds
- **AND** idle timeout is set to 60 seconds

#### Scenario: Graceful shutdown
- **WHEN** shutdown signal is received (SIGINT, SIGTERM)
- **THEN** server stops accepting new connections
- **AND** existing connections are allowed to complete within 30 seconds
- **AND** server shuts down cleanly

### Requirement: Health Check Endpoint
The application SHALL provide a health check endpoint.

#### Scenario: Health check request
- **WHEN** GET request is made to /health
- **THEN** response status is 200 OK
- **AND** response body contains JSON with status and database connection state

#### Scenario: Healthy response
- **WHEN** application and database are healthy
- **THEN** response JSON contains "status": "healthy"
- **AND** response JSON contains "database": "connected"

#### Scenario: Unhealthy database
- **WHEN** database connection is unavailable
- **THEN** response status is 503 Service Unavailable
- **AND** response JSON contains "status": "unhealthy"
- **AND** response JSON contains "database": "disconnected"

### Requirement: HTTP Middleware
The application SHALL use Chi middleware for cross-cutting concerns.

#### Scenario: Request logging
- **WHEN** HTTP request is received
- **THEN** request method, path, and timestamp are logged
- **AND** response status and duration are logged after completion

#### Scenario: Panic recovery
- **WHEN** handler panics
- **THEN** panic is recovered by middleware
- **AND** 500 status is returned to client
- **AND** panic details are logged

#### Scenario: Request ID tracking
- **WHEN** HTTP request is received
- **THEN** unique request ID is generated or extracted from header
- **AND** request ID is included in all logs for that request
- **AND** request ID is returned in response header

### Requirement: HTTP Response Format
The application SHALL return consistent JSON responses.

#### Scenario: Success response
- **WHEN** request succeeds
- **THEN** response has appropriate 2xx status code
- **AND** response Content-Type is application/json
- **AND** response body is valid JSON

#### Scenario: Error response
- **WHEN** request fails
- **THEN** response has appropriate 4xx or 5xx status code
- **AND** response Content-Type is application/json
- **AND** response body contains error message in JSON format

### Requirement: Test Endpoint

The application SHALL provide a test endpoint for validating process execution and output capture.

#### Scenario: Authentication required

- **WHEN** GET request is made to `/api/test`
- **AND** authentication is enabled
- **THEN** request must include valid `Authorization: Bearer <key>` header
- **AND** request fails with 401 Unauthorized if authentication fails

#### Scenario: Test endpoint request

- **WHEN** GET request is made to /api/test
- **THEN** response status is 200 OK
- **AND** response body contains the output from executing the test script

#### Scenario: Test script file creation

- **WHEN** GET request is made to /api/test
- **AND** /tmp/trezo-funk-test.sh does not exist
- **THEN** file /tmp/trezo-funk-test.sh is created
- **AND** file contains the content: `echo "Hello trezo-funk-test"`

#### Scenario: Test script execution

- **WHEN** GET request is made to /api/test
- **THEN** /tmp/trezo-funk-test.sh is executed using Go's process execution mechanism
- **AND** STDOUT output from the script is captured
- **AND** captured output is returned in the response body

#### Scenario: Existing script file

- **WHEN** GET request is made to /api/test
- **AND** /tmp/trezo-funk-test.sh already exists
- **THEN** existing file is used (not overwritten)
- **AND** script is executed and output is returned

#### Scenario: Execution error handling

- **WHEN** script execution fails
- **THEN** response status is 500 Internal Server Error
- **AND** response contains error information

### Requirement: Deploy Endpoint

The application SHALL provide a POST endpoint at `/api/deploy` for uploading function binaries and environment variables to the database.

#### Scenario: Authentication required

- **WHEN** POST request is made to `/api/deploy`
- **AND** authentication is enabled
- **THEN** request must include valid `Authorization: Bearer <key>` header
- **AND** request fails with 401 Unauthorized if authentication fails

#### Scenario: Handler-Service Separation

- **WHEN** POST request is made to `/api/deploy`
- **THEN** HTTP handler focuses only on request/response concerns
- **AND** deployment business logic is delegated to a dedicated deployment service
- **AND** handler receives structured result from service and formats HTTP response
- **AND** all existing behavior and response formats are preserved

#### Scenario: Service-Based Request Processing

- **WHEN** POST request is made to `/api/deploy` with multipart form data
- **THEN** handler delegates form parsing to deployment service
- **AND** service extracts name, description, binary file, and environment variables
- **AND** service validates request using same validation rules as before
- **AND** service performs database upsert operation with transactional consistency
- **AND** service returns structured result to handler for HTTP response formatting

#### Scenario: Metadata type validation

- **WHEN** POST request is made to `/api/deploy` with environment variables
- **AND** environment variables include `META_TYPE`
- **THEN** deployment service validates `META_TYPE` value
- **AND** only `default`, `process`, and `upload-handler` are allowed values
- **AND** if `META_TYPE` has unknown value, deployment fails with 400 Bad Request
- **AND** error message indicates invalid `META_TYPE` value
- **AND** if `META_TYPE` is not provided, deployment fails with 400 Bad Request
- **AND** error message indicates `META_TYPE` is required

#### Scenario: Long-running process detection

- **WHEN** POST request is made to `/api/deploy` with environment variables
- **AND** environment variables include `META_TYPE=process`
- **THEN** deployment service detects this as a long-running process deployment
- **AND** service stores all environment variables in database (including all `META_*` variables)
- **AND** service performs full binary validation (filesystem checks) before starting process
- **AND** if function already exists with a running process, existing process is stopped first
- **AND** new process is started immediately after successful deployment
- **AND** process PID is stored in database

#### Scenario: Process start on deployment

- **WHEN** POST request is made to `/api/deploy` with `META_TYPE=process` environment variable
- **AND** deployment succeeds
- **THEN** long-running process is started immediately after database upsert
- **AND** binary is validated using full filesystem checks (not just in-memory validation)
- **AND** process PID is captured and stored in database
- **AND** if process start fails, deployment returns error response

#### Scenario: Process stop on re-deployment

- **WHEN** POST request is made to `/api/deploy` with `META_TYPE=process` environment variable
- **AND** function with same name already exists
- **AND** existing function has a non-null PID in database
- **THEN** existing process is stopped (SIGTERM, then SIGKILL if needed) before deploying new version
- **AND** PID is cleared from database
- **AND** new process is started after successful deployment
- **AND** new PID is stored in database

#### Scenario: Error Handling Through Service Layer

- **WHEN** deployment error occurs during processing
- **THEN** service returns structured error information to handler
- **AND** handler maps service errors to appropriate HTTP status codes
- **AND** error response format remains identical to existing behavior
- **AND** all validation errors, database errors, and parsing errors are handled consistently
- **AND** process start errors are returned as deployment errors
- **AND** `META_TYPE` validation errors are returned as 400 Bad Request

#### Scenario: Response Formatting

- **WHEN** deployment completes successfully
- **THEN** service returns deployment result with function metadata
- **AND** handler formats response using same JSON structure as before
- **AND** status code is 201 Created for new functions, 200 OK for updates
- **AND** response Content-Type remains application/json

#### Scenario: Metadata variable storage

- **WHEN** POST request is made to `/api/deploy` with environment variables
- **AND** environment variables include `META_*` prefixed variables (e.g., `META_TYPE`, `META_LOG_LEVEL`, `META_LOG_PREFIX`, `META_RUN_METHOD`)
- **THEN** all metadata variables are stored in database (no filtering)
- **AND** metadata variables are treated the same as user-defined environment variables
- **AND** all metadata variables are available to functions and processes during execution

### Requirement: Funk Execution Endpoint

The application SHALL provide a POST endpoint at `/api/funk/<function-name>` for executing deployed functions by name.

#### Scenario: Environment variable injection

- **WHEN** POST request is made to `/api/funk/<function-name>`
- **THEN** all environment variables associated with the function are retrieved from database
- **AND** all metadata variables (`META_*` prefixed) are included in environment variables
- **AND** environment variables are set in the execution environment before running the binary
- **AND** `SRV_PROTOCOL` environment variable is automatically injected with the protocol value (currently "http")
- **AND** binary is executed with environment variables available and JSON file path as argument (e.g., `VAR1=VALUE1 META_TYPE=default META_LOG_LEVEL=info SRV_PROTOCOL=http <binary> /tmp/trezo-funk/<id>-<update-time>.json`)

#### Scenario: Bounce check before execution

- **WHEN** POST request is made to `/api/funk/<function-name>`
- **AND** authentication is validated
- **THEN** function environment variables are retrieved from database (user-defined and metadata variables only)
- **AND** BounceManager is consulted with function environment variables from database (BounceManager ignores any SRV\_ variables if present, as they are server-provided and not relevant for bounce decisions)
- **AND** if BounceManager indicates bounce is required, request fails with 503 Service Unavailable
- **AND** bounce response contains bounce message from BounceManager
- **AND** function is not executed if bounce is required

#### Scenario: Bounce update after execution

- **WHEN** POST request is made to `/api/funk/<function-name>`
- **AND** function execution completes (success or failure)
- **THEN** BounceManager.Update() is called with function environment variables from database (BounceManager ignores any SRV\_ variables if present, as they are server-provided and not relevant for bounce decisions)
- **AND** update occurs regardless of execution success or failure

### Requirement: Function Deletion Endpoint

The application SHALL provide a DELETE endpoint at `/api/funk/<function-name>` for removing deployed functions and their associated data.

#### Scenario: Authentication required

- **WHEN** DELETE request is made to `/api/funk/<function-name>`
- **AND** authentication is enabled
- **THEN** request must include valid `Authorization: Bearer <key>` header
- **AND** request fails with 401 Unauthorized if authentication fails

#### Scenario: Successful function deletion

- **WHEN** DELETE request is made to `/api/funk/<function-name>` with a valid function name that exists in the database
- **THEN** response status is 200 OK
- **AND** response body is empty
- **AND** function record is deleted from database
- **AND** all environment variables associated with the function are deleted via CASCADE
- **AND** all cached binary files matching pattern `/tmp/trezo-funk/<id>-*` are deleted from filesystem
- **AND** all cached JSON payload files matching pattern `/tmp/trezo-funk/<id>-*.json` are deleted from filesystem

#### Scenario: Idempotent deletion behavior

- **WHEN** DELETE request is made to `/api/funk/<function-name>` with a function name that doesn't exist in the database
- **THEN** response status is 200 OK
- **AND** response body is empty
- **AND** no error is returned to client

#### Scenario: Function deletion with filesystem cleanup

- **WHEN** DELETE request is made to `/api/funk/<function-name>` for a function that has cached files
- **THEN** function is deleted from database first
- **AND** filesystem cleanup identifies all files matching pattern `/tmp/trezo-funk/<id>-*` where `id` is the function's database ID
- **AND** all matching binary files are deleted
- **AND** all matching JSON files (with `.json` extension) are deleted
- **AND** files for other functions with similar names are not affected

#### Scenario: Filesystem cleanup failure handling

- **WHEN** DELETE request is made to `/api/funk/<function-name>`
- **AND** database deletion succeeds
- **AND** filesystem cleanup fails (permission error, file system error)
- **THEN** response status is still 200 OK
- **AND** response body is empty
- **AND** cleanup error is logged
- **AND** deletion is considered successful from client perspective

#### Scenario: Database error during deletion

- **WHEN** DELETE request is made to `/api/funk/<function-name>`
- **AND** database deletion fails (connection error, query error)
- **THEN** response status is 500 Internal Server Error
- **AND** response body contains JSON error message
- **AND** no filesystem cleanup is attempted

#### Scenario: Handler-Service separation

- **WHEN** DELETE request is made to `/api/funk/<function-name>`
- **THEN** HTTP handler focuses only on request/response concerns
- **AND** deletion business logic is delegated to a dedicated deletion service
- **AND** handler receives structured result from service and formats HTTP response
- **AND** service handles both database and filesystem operations

#### Scenario: Safe function identification

- **WHEN** DELETE request is made to `/api/funk/test-funk`
- **THEN** only the function named `test-funk` is deleted
- **AND** functions with similar names like `test-funk-two` are not affected
- **AND** filesystem cleanup uses function ID to ensure only files for the deleted function are removed

### Requirement: API Key Authentication Middleware

The application SHALL provide authentication middleware to protect API endpoints with API key validation.

#### Scenario: Successful authentication

- **WHEN** request includes `Authorization: Bearer <valid-key>` header
- **AND** provided key matches configured `API_KEY`
- **AND** authentication is enabled (`DISABLE_AUTH` is not `"true"`)
- **THEN** request is allowed to proceed to handler
- **AND** response is generated normally

#### Scenario: Missing authorization header

- **WHEN** request to protected endpoint does not include `Authorization` header
- **AND** authentication is enabled
- **THEN** response status is 401 Unauthorized
- **AND** response body contains JSON: `{"error": "unauthorized"}`
- **AND** handler is not invoked

#### Scenario: Invalid authorization format

- **WHEN** request includes `Authorization` header without `Bearer ` prefix
- **AND** authentication is enabled
- **THEN** response status is 401 Unauthorized
- **AND** response body contains JSON: `{"error": "unauthorized"}`
- **AND** handler is not invoked

#### Scenario: Incorrect API key

- **WHEN** request includes `Authorization: Bearer <invalid-key>` header
- **AND** provided key does not match configured `API_KEY`
- **AND** authentication is enabled
- **THEN** response status is 401 Unauthorized
- **AND** response body contains JSON: `{"error": "unauthorized"}`
- **AND** handler is not invoked

#### Scenario: Authentication disabled

- **WHEN** request to protected endpoint is made
- **AND** `DISABLE_AUTH` is set to `"true"`
- **THEN** request is allowed to proceed without `Authorization` header
- **AND** API key validation is skipped
- **AND** handler is invoked normally

#### Scenario: Case-sensitive Bearer prefix

- **WHEN** request includes `Authorization` header with incorrect case (e.g., `bearer`, `BEARER`)
- **AND** authentication is enabled
- **THEN** response status is 401 Unauthorized
- **AND** response body contains JSON: `{"error": "unauthorized"}`

#### Scenario: Timing-safe comparison

- **WHEN** API key is validated
- **THEN** comparison uses constant-time algorithm to prevent timing attacks
- **AND** validation time is independent of where keys differ

### Requirement: Protected Endpoints

The application SHALL protect all API endpoints (except health check) with authentication middleware.

#### Scenario: Protected endpoints list

- **WHEN** application routes are configured
- **THEN** following endpoints require authentication:
  - `GET /api/test`
  - `POST /api/deploy`
  - `POST /api/funk/{function-name}`
  - `DELETE /api/funk/{function-name}`
- **AND** authentication middleware is applied to all `/api/*` routes

#### Scenario: Public health endpoint

- **WHEN** request is made to `GET /health`
- **THEN** no authentication is required
- **AND** request succeeds without `Authorization` header
- **AND** health check response is returned normally

#### Scenario: Authentication failure does not expose endpoint details

- **WHEN** request to protected endpoint fails authentication
- **THEN** response does not indicate whether endpoint exists
- **AND** response does not indicate reason for failure (missing vs invalid key)
- **AND** generic `{"error": "unauthorized"}` message is returned

### Requirement: CORS Middleware

The application SHALL provide CORS middleware to enable cross-origin requests from frontend applications.

#### Scenario: CORS headers on successful request

- **WHEN** request includes `Origin` header
- **AND** origin is allowed by CORS configuration
- **THEN** response includes `Access-Control-Allow-Origin` header
- **AND** response includes `Access-Control-Allow-Methods` header
- **AND** response includes `Access-Control-Allow-Headers` header

#### Scenario: CORS preflight request

- **WHEN** OPTIONS request is made to protected endpoint
- **AND** request includes `Origin` and `Access-Control-Request-Method` headers
- **THEN** response status is 200 OK
- **AND** response includes CORS headers
- **AND** authentication is not required for OPTIONS requests

#### Scenario: CORS applied before authentication

- **WHEN** request fails authentication
- **THEN** response still includes CORS headers
- **AND** frontend can read the error response

#### Scenario: CORS middleware ordering

- **WHEN** middleware stack is configured
- **THEN** CORS middleware is applied before authentication middleware
- **AND** all responses include appropriate CORS headers

### Requirement: Process Start Endpoint

The application SHALL provide a POST endpoint at `/api/process/{function-name}/start` for manually starting a long-running process.

#### Scenario: Authentication required

- **WHEN** POST request is made to `/api/process/{function-name}/start`
- **AND** authentication is enabled
- **THEN** request must include valid `Authorization: Bearer <key>` header
- **AND** request fails with 401 Unauthorized if authentication fails

#### Scenario: Successful process start

- **WHEN** POST request is made to `/api/process/{function-name}/start`
- **AND** function exists in database
- **AND** function is a long-running process (has `META_TYPE=process` in environment variables)
- **AND** process is not currently running
- **THEN** response status is 200 OK
- **AND** process is started (binary validation, spawn process, store PID)
- **AND** restart_count is reset to 0 (fresh start)
- **AND** MAX_PROCESS_TRY limit is bypassed (manual start only attempts once)
- **AND** response body contains JSON with process status

#### Scenario: Process already running

- **WHEN** POST request is made to `/api/process/{function-name}/start`
- **AND** process is already running (has non-null PID and process exists)
- **THEN** response status is 409 Conflict
- **AND** response body contains JSON error message indicating process is already running

#### Scenario: Function not found

- **WHEN** POST request is made to `/api/process/{function-name}/start`
- **AND** function name does not exist in database
- **THEN** response status is 404 Not Found
- **AND** response body contains JSON error message

#### Scenario: Non-process function

- **WHEN** POST request is made to `/api/process/{function-name}/start`
- **AND** function exists but is not a long-running process (no `META_TYPE=process` in environment variables)
- **THEN** response status is 400 Bad Request
- **AND** response body contains JSON error message indicating function is not a process

### Requirement: Process Stop Endpoint

The application SHALL provide a POST endpoint at `/api/process/{function-name}/stop` for stopping a running long-running process.

#### Scenario: Authentication required

- **WHEN** POST request is made to `/api/process/{function-name}/stop`
- **AND** authentication is enabled
- **THEN** request must include valid `Authorization: Bearer <key>` header
- **AND** request fails with 401 Unauthorized if authentication fails

#### Scenario: Successful process stop

- **WHEN** POST request is made to `/api/process/{function-name}/stop`
- **AND** function exists in database
- **AND** process is currently running (has non-null PID)
- **THEN** response status is 200 OK
- **AND** process is stopped (SIGTERM, then SIGKILL if needed)
- **AND** PID is cleared from database
- **AND** restart_count is reset to 0
- **AND** response body contains JSON confirmation

#### Scenario: Process not running

- **WHEN** POST request is made to `/api/process/{function-name}/stop`
- **AND** function exists but process is not running (PID is NULL or process doesn't exist)
- **THEN** response status is 200 OK
- **AND** PID is cleared from database (idempotent)
- **AND** response body contains JSON confirmation

#### Scenario: Function not found

- **WHEN** POST request is made to `/api/process/{function-name}/stop`
- **AND** function name does not exist in database
- **THEN** response status is 404 Not Found
- **AND** response body contains JSON error message

### Requirement: Process Disable Endpoint

The application SHALL provide a POST endpoint at `/api/process/{function-name}/disable` for disabling a long-running process so the scheduler ignores it.

#### Scenario: Authentication required

- **WHEN** POST request is made to `/api/process/{function-name}/disable`
- **AND** authentication is enabled
- **THEN** request must include valid `Authorization: Bearer <key>` header
- **AND** request fails with 401 Unauthorized if authentication fails

#### Scenario: Successful process disable

- **WHEN** POST request is made to `/api/process/{function-name}/disable`
- **AND** function exists in database
- **AND** function is a long-running process
- **THEN** response status is 200 OK
- **AND** `enabled` column is set to false in database
- **AND** scheduler will no longer monitor or restart this process
- **AND** if process is running, it continues running but won't be restarted if it crashes
- **AND** response body contains JSON confirmation

#### Scenario: Function not found

- **WHEN** POST request is made to `/api/process/{function-name}/disable`
- **AND** function name does not exist in database
- **THEN** response status is 404 Not Found
- **AND** response body contains JSON error message

#### Scenario: Non-process function

- **WHEN** POST request is made to `/api/process/{function-name}/disable`
- **AND** function exists but is not a long-running process
- **THEN** response status is 400 Bad Request
- **AND** response body contains JSON error message indicating function is not a process

### Requirement: Process Enable Endpoint

The application SHALL provide a POST endpoint at `/api/process/{function-name}/enable` for enabling a disabled long-running process.

#### Scenario: Authentication required

- **WHEN** POST request is made to `/api/process/{function-name}/enable`
- **AND** authentication is enabled
- **THEN** request must include valid `Authorization: Bearer <key>` header
- **AND** request fails with 401 Unauthorized if authentication fails

#### Scenario: Successful process enable

- **WHEN** POST request is made to `/api/process/{function-name}/enable`
- **AND** function exists in database
- **AND** function is a long-running process
- **THEN** response status is 200 OK
- **AND** `enabled` column is set to true in database
- **AND** scheduler will monitor and restart this process if it crashes
- **AND** response body contains JSON confirmation

#### Scenario: Function not found

- **WHEN** POST request is made to `/api/process/{function-name}/enable`
- **AND** function name does not exist in database
- **THEN** response status is 404 Not Found
- **AND** response body contains JSON error message

#### Scenario: Non-process function

- **WHEN** POST request is made to `/api/process/{function-name}/enable`
- **AND** function exists but is not a long-running process
- **THEN** response status is 400 Bad Request
- **AND** response body contains JSON error message indicating function is not a process

### Requirement: Status Overview Endpoint

The application SHALL provide a GET endpoint at `/api/status` for retrieving an overview of all deployed functions and processes (and process status).

#### Scenario: Authentication required

- **WHEN** GET request is made to `/api/status`
- **AND** authentication is enabled
- **THEN** request must include valid `Authorization: Bearer <key>` header
- **AND** request fails with 401 Unauthorized if authentication fails

#### Scenario: Successful overview retrieval

- **WHEN** GET request is made to `/api/status`
- **THEN** response status is 200 OK
- **AND** response body contains JSON array of all functions
- **AND** each function entry includes:
  - `name` (string)
  - `is_process` (boolean) - true if function is a long-running process
  - `process_status` (object or null) - process details if is_process is true, null otherwise
- **AND** process_status object includes:
  - `enabled` (boolean) - whether scheduler monitors this process
  - `restart_count` (integer) - number of automatic restarts
  - `running` (boolean) - whether process is currently running (PID exists and process exists)

#### Scenario: Empty deployment

- **WHEN** GET request is made to `/api/status`
- **AND** no functions are deployed
- **THEN** response status is 200 OK
- **AND** response body contains empty array: `{"functions": []}`

#### Scenario: Mixed functions and processes

- **WHEN** GET request is made to `/api/status`
- **AND** database contains both regular functions and long-running processes
- **THEN** response includes all functions
- **AND** regular functions have `is_process: false` and `process_status: null`
- **AND** process functions have `is_process: true` and detailed `process_status` object

#### Scenario: Database error handling

- **WHEN** GET request is made to `/api/status`
- **AND** database query fails
- **THEN** response status is 500 Internal Server Error
- **AND** response body contains JSON error message

### Requirement: Resource Delete Endpoint

The application SHALL provide a DELETE endpoint at `/api/resource/<name>/delete` for removing functions and processes, automatically stopping running processes before deletion.

#### Scenario: Authentication required

- **WHEN** DELETE request is made to `/api/resource/<name>/delete`
- **AND** authentication is enabled
- **THEN** request must include valid `Authorization: Bearer <key>` header
- **AND** request fails with 401 Unauthorized if authentication fails

#### Scenario: Successful deletion of running process

- **WHEN** DELETE request is made to `/api/resource/<name>/delete`
- **AND** resource exists in database as a long-running process
- **AND** process is currently running (has non-null PID)
- **THEN** process is stopped first (SIGTERM, then SIGKILL if needed)
- **AND** PID is cleared from database
- **AND** function record is deleted from database
- **AND** all environment variables associated with the function are deleted via CASCADE
- **AND** all cached binary files matching pattern `/tmp/trezo-funk/<id>-*` are deleted from filesystem
- **AND** all cached JSON payload files matching pattern `/tmp/trezo-funk/<id>-*.json` are deleted from filesystem
- **AND** response status is 200 OK
- **AND** response body is empty

#### Scenario: Successful deletion of stopped process

- **WHEN** DELETE request is made to `/api/resource/<name>/delete`
- **AND** resource exists in database as a long-running process
- **AND** process is not running (PID is NULL or process doesn't exist)
- **THEN** function record is deleted from database directly (no stop needed)
- **AND** all environment variables associated with the function are deleted via CASCADE
- **AND** all cached binary files matching pattern `/tmp/trezo-funk/<id>-*` are deleted from filesystem
- **AND** all cached JSON payload files matching pattern `/tmp/trezo-funk/<id>-*.json` are deleted from filesystem
- **AND** response status is 200 OK
- **AND** response body is empty

#### Scenario: Successful deletion of regular function

- **WHEN** DELETE request is made to `/api/resource/<name>/delete`
- **AND** resource exists in database as a regular function (not a process)
- **THEN** function record is deleted from database
- **AND** all environment variables associated with the function are deleted via CASCADE
- **AND** all cached binary files matching pattern `/tmp/trezo-funk/<id>-*` are deleted from filesystem
- **AND** all cached JSON payload files matching pattern `/tmp/trezo-funk/<id>-*.json` are deleted from filesystem
- **AND** response status is 200 OK
- **AND** response body is empty

#### Scenario: Idempotent deletion behavior

- **WHEN** DELETE request is made to `/api/resource/<name>/delete`
- **AND** resource name does not exist in database
- **THEN** response status is 200 OK
- **AND** response body is empty
- **AND** no error is returned to client

#### Scenario: Process stop failure handling

- **WHEN** DELETE request is made to `/api/resource/<name>/delete`
- **AND** resource exists as a running process
- **AND** process stop fails (process not found, permission error)
- **THEN** stop error is logged
- **AND** deletion continues (function record and files are still deleted)
- **AND** response status is 200 OK
- **AND** response body is empty

#### Scenario: Database error during deletion

- **WHEN** DELETE request is made to `/api/resource/<name>/delete`
- **AND** database deletion fails (connection error, query error)
- **THEN** response status is 500 Internal Server Error
- **AND** response body contains JSON error message
- **AND** no filesystem cleanup is attempted

#### Scenario: Filesystem cleanup failure handling

- **WHEN** DELETE request is made to `/api/resource/<name>/delete`
- **AND** database deletion succeeds
- **AND** filesystem cleanup fails (permission error, file system error)
- **THEN** response status is still 200 OK
- **AND** response body is empty
- **AND** cleanup error is logged
- **AND** deletion is considered successful from client perspective

#### Scenario: Handler-Service separation

- **WHEN** DELETE request is made to `/api/resource/<name>/delete`
- **THEN** HTTP handler focuses only on request/response concerns
- **AND** deletion business logic is delegated to deletion service
- **AND** process stopping logic is delegated to process management service
- **AND** handler receives structured result from service and formats HTTP response

### Requirement: Auth Login Endpoint

The application SHALL provide a POST endpoint at `/api/auth/login` for authenticating users and issuing JWT tokens.

#### Scenario: No authentication required

- **WHEN** POST request is made to `/api/auth/login`
- **THEN** no authentication is required
- **AND** request is allowed without `Authorization` header

#### Scenario: Successful login

- **WHEN** POST request is made to `/api/auth/login`
- **AND** request body contains valid JSON with credentials in "data" field
- **AND** "login" function exists in database
- **AND** "login" function returns `{ "login": "success", "user_id": "...", "claims": {...} }`
- **THEN** response status is 200 OK
- **AND** response body contains JSON with `token` (JWT string) and `expires_at` (ISO 8601 timestamp)
- **AND** JWT contains `sub` claim with user_id value
- **AND** JWT contains `iat` claim with issued timestamp
- **AND** JWT contains `exp` claim with expiration timestamp
- **AND** JWT contains custom claims from login function response

#### Scenario: Login failure

- **WHEN** POST request is made to `/api/auth/login`
- **AND** "login" function returns `{ "login": "failure", "reason": "..." }`
- **THEN** response status is 401 Unauthorized
- **AND** response body contains JSON with `error` field containing the reason

#### Scenario: Login function not deployed

- **WHEN** POST request is made to `/api/auth/login`
- **AND** "login" function does not exist in database
- **THEN** response status is 503 Service Unavailable
- **AND** response body contains JSON error message indicating login is not configured

#### Scenario: Login function execution error

- **WHEN** POST request is made to `/api/auth/login`
- **AND** "login" function execution fails (non-zero exit, invalid output)
- **THEN** response status is 500 Internal Server Error
- **AND** response body contains JSON error message

#### Scenario: Invalid login function response

- **WHEN** POST request is made to `/api/auth/login`
- **AND** "login" function returns JSON without required `login` field
- **THEN** response status is 500 Internal Server Error
- **AND** response body contains JSON error message indicating invalid login function response

#### Scenario: Missing user_id on success

- **WHEN** POST request is made to `/api/auth/login`
- **AND** "login" function returns `{ "login": "success" }` without `user_id`
- **THEN** response status is 500 Internal Server Error
- **AND** response body contains JSON error message indicating user_id is required

#### Scenario: JWT not configured

- **WHEN** POST request is made to `/api/auth/login`
- **AND** `JWT_SECRET` environment variable is not configured
- **THEN** response status is 503 Service Unavailable
- **AND** response body contains JSON error message indicating JWT is not configured

#### Scenario: Bounce check before login execution

- **WHEN** POST request is made to `/api/auth/login`
- **AND** "login" function exists in database
- **THEN** login function environment variables are retrieved from database (user-defined and metadata variables only)
- **AND** BounceManager is consulted with login function environment variables from database (SRV\_ variables are not included as they are server-provided and created on the fly)
- **AND** if BounceManager indicates bounce is required, request fails with 503 Service Unavailable
- **AND** bounce response contains bounce message from BounceManager
- **AND** login function is not executed if bounce is required

#### Scenario: Bounce update after login execution

- **WHEN** POST request is made to `/api/auth/login`
- **AND** login function execution completes (success or failure)
- **THEN** BounceManager.Update() is called with login function environment variables from database (SRV\_ variables are not included as they are server-provided and created on the fly)
- **AND** update occurs regardless of execution success or failure

### Requirement: Reserved Login Function Name

The application SHALL reserve the function name "login" for authentication purposes.

#### Scenario: Block direct login function execution

- **WHEN** POST request is made to `/api/funk/login`
- **THEN** response status is 404 Not Found
- **AND** response body contains JSON error message
- **AND** login function is not executed

#### Scenario: Login function accessible only via auth endpoint

- **WHEN** login function is deployed
- **THEN** function can only be executed via `POST /api/auth/login`
- **AND** function cannot be executed via `POST /api/funk/login`

### Requirement: Login Function Deployment Restrictions

The application SHALL enforce restrictions on how the "login" function can be deployed.

#### Scenario: Block login function as process

- **WHEN** POST request is made to `/api/deploy`
- **AND** function name is "login"
- **AND** environment variables include `PROCESS=true`
- **THEN** response status is 400 Bad Request
- **AND** response body contains JSON error message indicating login function cannot be a process
- **AND** function is not deployed

#### Scenario: Allow login function deployment

- **WHEN** POST request is made to `/api/deploy`
- **AND** function name is "login"
- **AND** environment variables do not include `PROCESS=true`
- **THEN** deployment proceeds normally
- **AND** function is stored in database

### Requirement: Auth Sign-Up Endpoint

The application SHALL provide a POST endpoint at `/api/auth/sign-up` for user registration.

#### Scenario: No authentication required

- **WHEN** POST request is made to `/api/auth/sign-up`
- **THEN** no authentication is required
- **AND** request is allowed without `Authorization` header

#### Scenario: Successful sign-up execution

- **WHEN** POST request is made to `/api/auth/sign-up`
- **AND** request body contains valid JSON with registration data in "data" field
- **AND** "sign-up" function exists in database
- **AND** "sign-up" function executes successfully and returns valid JSON
- **THEN** response status is 200 OK
- **AND** response body contains the exact JSON output from the sign-up function
- **AND** response Content-Type is application/json
- **NOTE**: Unlike login endpoint, sign-up has no restrictions on response format - any valid JSON is accepted

#### Scenario: Sign-up function not deployed

- **WHEN** POST request is made to `/api/auth/sign-up`
- **AND** "sign-up" function does not exist in database
- **THEN** response status is 404 Not Found
- **AND** response body contains JSON error message indicating sign-up function not found

#### Scenario: Sign-up function execution error

- **WHEN** POST request is made to `/api/auth/sign-up`
- **AND** "sign-up" function execution fails (non-zero exit, invalid output)
- **THEN** response status is 500 Internal Server Error
- **AND** response body contains JSON error message

#### Scenario: Invalid JSON output from sign-up function

- **WHEN** POST request is made to `/api/auth/sign-up`
- **AND** "sign-up" function executes but returns invalid JSON
- **THEN** response status is 500 Internal Server Error
- **AND** response body contains JSON error message indicating invalid output format

#### Scenario: Bounce check before sign-up execution

- **WHEN** POST request is made to `/api/auth/sign-up`
- **AND** "sign-up" function exists in database
- **THEN** sign-up function environment variables are retrieved from database (user-defined and metadata variables only)
- **AND** BounceManager is consulted with sign-up function environment variables from database (SRV\_ variables are not included as they are server-provided and created on the fly)
- **AND** if BounceManager indicates bounce is required, request fails with 503 Service Unavailable
- **AND** bounce response contains bounce message from BounceManager
- **AND** sign-up function is not executed if bounce is required

#### Scenario: Bounce update after sign-up execution

- **WHEN** POST request is made to `/api/auth/sign-up`
- **AND** sign-up function execution completes (success or failure)
- **THEN** BounceManager.Update() is called with sign-up function environment variables from database (SRV\_ variables are not included as they are server-provided and created on the fly)
- **AND** update occurs regardless of execution success or failure

### Requirement: Reserved Sign-Up Function Name

The application SHALL reserve the function name "sign-up" for registration purposes.

#### Scenario: Block direct sign-up function execution

- **WHEN** POST request is made to `/api/funk/sign-up`
- **THEN** response status is 404 Not Found
- **AND** response body contains JSON error message
- **AND** sign-up function is not executed

#### Scenario: Sign-up function accessible only via auth endpoint

- **WHEN** sign-up function is deployed
- **THEN** function can only be executed via `POST /api/auth/sign-up`
- **AND** function cannot be executed via `POST /api/funk/sign-up`

### Requirement: Sign-Up Function Deployment Restrictions

The application SHALL enforce restrictions on how the "sign-up" function can be deployed.

#### Scenario: Block sign-up function as process

- **WHEN** POST request is made to `/api/deploy`
- **AND** function name is "sign-up"
- **AND** environment variables include `PROCESS=true`
- **THEN** response status is 400 Bad Request
- **AND** response body contains JSON error message indicating sign-up function cannot be a process
- **AND** function is not deployed

#### Scenario: Allow sign-up function deployment

- **WHEN** POST request is made to `/api/deploy`
- **AND** function name is "sign-up"
- **AND** environment variables do not include `PROCESS=true`
- **THEN** deployment proceeds normally
- **AND** function is stored in database

### Requirement: PROTOCOL Environment Variable Injection

The application SHALL automatically inject server-related environment variables with `SRV_` prefix into all function executions to enable proper URL construction for function-to-function calls.

#### Scenario: SRV_ variables automatic injection for all functions

- **WHEN** POST request is made to `/api/funk/<function-name>` for any function
- **THEN** `SRV_JSON_OUT` environment variable is automatically injected with the output file path
- **AND** `SRV_INTERNAL_KEY` environment variable is automatically injected with the internal key for function-to-function calls
- **AND** `SRV_PROTOCOL` environment variable is automatically injected (currently "http", will be "https" when SSL support is added)
- **AND** `SRV_PORT` environment variable is automatically injected with the server's listening port (from `SERVER_PORT` config, default 8080)
- **AND** all `SRV_*` variables are available to the function during execution
- **AND** functions can construct server URLs using `SRV_PROTOCOL` and `SRV_PORT` (host is always "localhost" for function-to-function calls)
- **AND** when functions forward the internal key in HTTP headers, they must use the `INTERNAL_KEY` header name (not `SRV_INTERNAL_KEY`)

#### Scenario: SRV_ variables for long-running processes

- **WHEN** long-running process is started (via deployment with `META_TYPE=process` or via `/api/process/{function-name}/start`)
- **THEN** `SRV_INTERNAL_KEY` environment variable is automatically injected into the process environment
- **AND** `SRV_PROTOCOL` environment variable is automatically injected into the process environment (currently "http")
- **AND** `SRV_PORT` environment variable is automatically injected with the server's listening port
- **AND** internal key, protocol and port values are obtained from server configuration
- **AND** `SRV_INTERNAL_KEY`, `SRV_PROTOCOL` and `SRV_PORT` values remain available for the lifetime of the process
- **AND** processes can construct server URLs using these variables for function-to-function calls
- **AND** when processes forward the internal key in HTTP headers, they must use the `INTERNAL_KEY` header name (not `SRV_INTERNAL_KEY`)

#### Scenario: Server variable prefix convention

- **WHEN** any function or process is executed
- **THEN** all server-created environment variables use the `SRV_` prefix
- **AND** `SRV_` prefixed variables are distinct from user-defined variables and metadata variables (`META_*`)
- **AND** functions can reliably identify which variables are provided by the server infrastructure

### Requirement: File Upload Endpoint

The application SHALL provide a POST endpoint at `/api/upload` for uploading files that can be processed by deployed handler functions.

#### Scenario: Authentication required

- **WHEN** POST request is made to `/api/upload`
- **AND** authentication is enabled
- **THEN** request must include valid JWT token in `Authorization: Bearer <token>` header
- **AND** request fails with 401 Unauthorized if authentication fails
- **AND** JWT authentication is used (not API key authentication)

#### Scenario: Multipart form data upload

- **WHEN** POST request is made to `/api/upload` with multipart/form-data
- **THEN** request must include `file` form field containing the uploaded file
- **AND** request must include `handler` form field containing the name of the handler function
- **AND** `RUN_METHOD` form field is no longer used (ignored if provided)

#### Scenario: Upload handler validation

- **WHEN** POST request is made to `/api/upload` with handler function name
- **THEN** system queries database to verify handler function exists
- **AND** system checks that handler function has `META_TYPE=upload-handler` in environment variables
- **AND** if handler function doesn't exist, request fails with 400 Bad Request
- **AND** if handler function exists but doesn't have `META_TYPE=upload-handler`, request fails with 400 Bad Request
- **AND** error response indicates handler function not found or not an upload handler
- **AND** file is not uploaded if handler function validation fails

#### Scenario: File storage

- **WHEN** file is successfully uploaded
- **THEN** file is saved to `/uploads` directory
- **AND** original filename is preserved
- **AND** `/uploads` directory is created if it doesn't exist
- **AND** file permissions allow read access

#### Scenario: Synchronous handler execution

- **WHEN** POST request is made to `/api/upload`
- **AND** handler function has `META_RUN_METHOD=sync` (or `META_RUN_METHOD` not provided, defaults to "sync")
- **AND** file is successfully uploaded
- **THEN** handler function is executed with file path as argument
- **AND** file path is passed directly as command-line argument (not wrapped in JSON)
- **AND** request waits for handler function execution to complete
- **AND** response contains handler function output (same format as `/api/funk` endpoint)
- **AND** response status is 200 OK on success
- **AND** response status is 500 Internal Server Error if handler execution fails

#### Scenario: Asynchronous handler execution

- **WHEN** POST request is made to `/api/upload`
- **AND** handler function has `META_RUN_METHOD=async` in environment variables
- **AND** file is successfully uploaded
- **THEN** handler function is executed in background goroutine
- **AND** file path is passed directly as command-line argument (not wrapped in JSON)
- **AND** request returns immediately after file upload (does not wait for handler execution)
- **AND** response contains `{ "status": "success" }` with 200 OK status
- **AND** handler execution errors are logged but don't affect response

#### Scenario: Asynchronous execution error response

- **WHEN** POST request is made to `/api/upload`
- **AND** handler function has `META_RUN_METHOD=async`
- **AND** file upload fails
- **THEN** response contains `{ "status": "error", "message": "<error-message>" }`
- **AND** response status is appropriate error code (400, 500, etc.)

#### Scenario: File upload errors

- **WHEN** file upload fails (filesystem error, permission error, etc.)
- **THEN** response status is 500 Internal Server Error
- **AND** response contains error message indicating upload failure
- **AND** no file is saved if upload fails

#### Scenario: Bounce check before handler execution

- **WHEN** POST request is made to `/api/upload`
- **AND** handler function exists and is validated
- **AND** file is successfully uploaded
- **THEN** handler function environment variables are retrieved from database (already available from validation, user-defined and metadata variables only)
- **AND** BounceManager is consulted with handler function environment variables from database (SRV\_ variables are not included as they are server-provided and created on the fly)
- **AND** if BounceManager indicates bounce is required, request fails with 503 Service Unavailable
- **AND** bounce response contains bounce message from BounceManager
- **AND** handler function is not executed if bounce is required

#### Scenario: Bounce update after handler execution

- **WHEN** POST request is made to `/api/upload`
- **AND** handler function execution completes (success or failure, sync or async)
- **THEN** BounceManager.Update() is called with handler function environment variables from database (SRV\_ variables are not included as they are server-provided and created on the fly)
- **AND** update occurs regardless of execution success or failure
- **AND** update occurs for both synchronous and asynchronous execution modes

### Requirement: API Package Organization

The application SHALL organize HTTP API handlers into subdirectories based on access level and purpose.

#### Scenario: Common utilities package

- **WHEN** HTTP handlers need shared utilities
- **THEN** common utilities (response formatting, error handling) are located in `internal/server/api/common/` package
- **AND** common package provides `RespondJSON`, `RespondSuccess`, and error handling functions
- **AND** all handler packages import from `trezo-funk/internal/server/api/common` to use shared utilities

#### Scenario: Public endpoints package

- **WHEN** HTTP handlers serve public endpoints (no authentication required)
- **THEN** public endpoint handlers are located in `internal/server/api/public/` package
- **AND** public package contains handlers for endpoints like health checks
- **AND** public endpoints are accessible without authentication

#### Scenario: User endpoints package

- **WHEN** HTTP handlers serve user-authenticated endpoints (JWT required)
- **THEN** user endpoint handlers are located in `internal/server/api/user/` package
- **AND** user package contains handlers for endpoints like authentication, function execution, and file uploads
- **AND** user endpoints require JWT authentication

#### Scenario: Admin endpoints package

- **WHEN** HTTP handlers serve admin-only endpoints (API key required)
- **THEN** admin endpoint handlers are located in `internal/server/api/admin/` package
- **AND** admin package contains handlers for endpoints like deployment, resource deletion, status, and process management
- **AND** admin endpoints require API key authentication

#### Scenario: Package import structure

- **WHEN** router or other code imports API handlers
- **THEN** imports use explicit package paths: `trezo-funk/internal/server/api/common`, `trezo-funk/internal/server/api/public`, `trezo-funk/internal/server/api/user`, `trezo-funk/internal/server/api/admin`
- **AND** each package name matches its directory name (common, public, user, admin)
- **AND** handler functions are accessed via their respective package names

#### Scenario: Test file organization

- **WHEN** test files exist for API handlers
- **THEN** test files are located alongside their corresponding source files in the same package directory
- **AND** test files use the same package name as their source files
- **AND** test files follow Go naming convention (`*_test.go`)

