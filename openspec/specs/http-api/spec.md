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

#### Scenario: Error Handling Through Service Layer

- **WHEN** deployment error occurs during processing
- **THEN** service returns structured error information to handler
- **AND** handler maps service errors to appropriate HTTP status codes
- **AND** error response format remains identical to existing behavior
- **AND** all validation errors, database errors, and parsing errors are handled consistently

#### Scenario: Response Formatting

- **WHEN** deployment completes successfully
- **THEN** service returns deployment result with function metadata
- **AND** handler formats response using same JSON structure as before
- **AND** status code is 201 Created for new functions, 200 OK for updates
- **AND** response Content-Type remains application/json

#### Scenario: Backward Compatibility

- **WHEN** existing client makes POST request to `/api/deploy`
- **THEN** all request formats continue to work identically
- **AND** all response formats remain unchanged
- **AND** all validation rules and error messages are preserved
- **AND** no breaking changes to external API contract

### Requirement: Funk Execution Endpoint

The application SHALL provide a POST endpoint at `/api/funk/<function-name>` for executing deployed functions by name.

#### Scenario: Successful function execution

- **WHEN** POST request is made to `/api/funk/<function-name>` with a valid function name that exists in the database
- **AND** request body contains valid JSON with a "data" field containing the payload
- **THEN** response status is 200 OK
- **AND** function binary is retrieved from database or filesystem cache
- **AND** binary file is created at `/tmp/trezo-funk/<id>-<update-time>` if it doesn't exist
- **AND** the value of the "data" field from request body is serialized to JSON and written to `/tmp/trezo-funk/<id>-<update-time>.json`
- **AND** function binary is executed with environment variables from database
- **AND** JSON file path `/tmp/trezo-funk/<id>-<update-time>.json` is passed as command-line argument to the binary
- **AND** STDOUT output from binary execution is captured
- **AND** STDOUT output is validated as valid JSON
- **AND** validated JSON output is returned in response body with Content-Type application/json

#### Scenario: Function not found

- **WHEN** POST request is made to `/api/funk/<function-name>` with a function name that doesn't exist in the database
- **THEN** response status is 404 Not Found
- **AND** response body contains JSON error message indicating function not found

#### Scenario: Binary file caching

- **WHEN** POST request is made to `/api/funk/<function-name>` for the first time
- **THEN** function binary is retrieved from database
- **AND** binary file is written to `/tmp/trezo-funk/<id>-<update-time>`
- **AND** file permissions are set to allow execution (0755)

#### Scenario: Cached binary reuse

- **WHEN** POST request is made to `/api/funk/<function-name>`
- **AND** binary file already exists at `/tmp/trezo-funk/<id>-<update-time>` with matching update time
- **THEN** binary file is not re-fetched from database
- **AND** existing cached binary is used for execution

#### Scenario: Binary cache invalidation on update

- **WHEN** function is updated in database (new updated_at timestamp)
- **AND** POST request is made to `/api/funk/<function-name>`
- **THEN** old cached binary file (if exists) is not used
- **AND** new binary is fetched from database
- **AND** new binary file is written to `/tmp/trezo-funk/<id>-<new-update-time>`

#### Scenario: Environment variable injection

- **WHEN** POST request is made to `/api/funk/<function-name>`
- **THEN** all environment variables associated with the function are retrieved from database
- **AND** environment variables are set in the execution environment before running the binary
- **AND** binary is executed with environment variables available and JSON file path as argument (e.g., `VAR1=VALUE1 VAR2=VALUE2 <binary> /tmp/trezo-funk/<id>-<update-time>.json`)

#### Scenario: Payload file creation and argument passing

- **WHEN** POST request is made to `/api/funk/<function-name>` with request body containing valid JSON with a "data" field
- **THEN** request body is parsed as JSON
- **AND** the "data" field is extracted from the request body
- **AND** the value of the "data" field is serialized to JSON and written to `/tmp/trezo-funk/<id>-<update-time>.json`
- **AND** file is created before binary execution
- **AND** JSON file path `/tmp/trezo-funk/<id>-<update-time>.json` is passed as the first command-line argument to the binary
- **AND** binary receives the file path as an argument and can read the payload from that file

#### Scenario: Execution error handling

- **WHEN** binary execution fails (non-zero exit code or execution error)
- **THEN** response status is 500 Internal Server Error
- **AND** response body contains JSON error message with execution error details
- **AND** STDOUT output (if any) may be included in error response for debugging

#### Scenario: Invalid JSON output from function

- **WHEN** binary execution succeeds (zero exit code)
- **AND** STDOUT output from binary is not valid JSON
- **THEN** response status is 500 Internal Server Error
- **AND** response body contains JSON error message indicating invalid output format
- **AND** execution is considered failed

#### Scenario: STDOUT capture and JSON validation

- **WHEN** binary execution succeeds (zero exit code)
- **AND** STDOUT output from binary is valid JSON
- **THEN** STDOUT output is captured
- **AND** output is validated as valid JSON
- **AND** validated JSON is returned in response body with Content-Type application/json
- **AND** response status is 200 OK

#### Scenario: Database error during execution

- **WHEN** POST request is made to `/api/funk/<function-name>`
- **AND** database query fails (connection error, query error)
- **THEN** response status is 500 Internal Server Error
- **AND** response body contains JSON error message

#### Scenario: File system error handling

- **WHEN** POST request is made to `/api/funk/<function-name>`
- **AND** file system operation fails (cannot create directory, cannot write file, cannot set permissions)
- **THEN** response status is 500 Internal Server Error
- **AND** response body contains JSON error message

#### Scenario: Missing data field

- **WHEN** POST request is made to `/api/funk/<function-name>` with request body that doesn't contain a "data" field
- **THEN** response status is 400 Bad Request
- **AND** response body contains JSON error message indicating that "data" field is required

#### Scenario: Invalid JSON request body

- **WHEN** POST request is made to `/api/funk/<function-name>` with request body that is not valid JSON
- **THEN** response status is 400 Bad Request
- **AND** response body contains JSON error message indicating that request body must be valid JSON

#### Scenario: Old binary cleanup

- **WHEN** POST request is made to `/api/funk/<function-name>` and execution completes
- **THEN** HTTP response is sent to client
- **AND** after response is sent, cleanup process identifies all binary files matching pattern `/tmp/trezo-funk/<id>-*` for the function
- **AND** all old binary files are deleted, keeping only the binary with the latest update time
- **AND** cleanup does not block or delay the HTTP response

#### Scenario: Cleanup failure handling

- **WHEN** binary cleanup fails (file system error, permission error)
- **THEN** HTTP response is not affected (already sent)
- **AND** cleanup error is logged
- **AND** execution is considered successful from client perspective

### Requirement: Function Deletion Endpoint

The application SHALL provide a DELETE endpoint at `/api/funk/<function-name>` for removing deployed functions and their associated data.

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

