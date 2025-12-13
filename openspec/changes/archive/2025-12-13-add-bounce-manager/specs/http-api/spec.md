## MODIFIED Requirements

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
