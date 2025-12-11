## MODIFIED Requirements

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

### Requirement: Funk Execution Endpoint

The application SHALL provide a POST endpoint at `/api/funk/<function-name>` for executing deployed functions by name.

#### Scenario: Environment variable injection

- **WHEN** POST request is made to `/api/funk/<function-name>`
- **THEN** all environment variables associated with the function are retrieved from database
- **AND** all metadata variables (`META_*` prefixed) are included in environment variables
- **AND** environment variables are set in the execution environment before running the binary
- **AND** `PROTOCOL` environment variable is automatically injected with the protocol value (currently "http")
- **AND** binary is executed with environment variables available and JSON file path as argument (e.g., `VAR1=VALUE1 META_TYPE=default META_LOG_LEVEL=info PROTOCOL=http <binary> /tmp/trezo-funk/<id>-<update-time>.json`)
