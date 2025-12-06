## ADDED Requirements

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

## MODIFIED Requirements

### Requirement: Funk Execution Endpoint

The application SHALL provide a POST endpoint at `/api/funk/<function-name>` for executing deployed functions by name.

#### Scenario: JWT authentication required (no INTERNAL_ID)

- **WHEN** POST request is made to `/api/funk/<function-name>`
- **AND** `INTERNAL_ID` header is not provided
- **THEN** request must include valid JWT in `Authorization: Bearer <token>` header
- **AND** JWT must be signed with configured `JWT_SECRET`
- **AND** JWT must not be expired
- **AND** request fails with 401 Unauthorized if JWT is missing, invalid, or expired
- **NOTE**: Functions are not inherently "internal" or "user-facing" - authentication method is determined by whether `INTERNAL_ID` is provided in the request

#### Scenario: JWT validation (when INTERNAL_ID not provided)

- **WHEN** POST request is made to `/api/funk/<function-name>`
- **AND** `INTERNAL_ID` header is not provided
- **AND** `Authorization: Bearer <token>` header is present
- **AND** token has JWT format (three dot-separated parts)
- **THEN** token is validated as JWT
- **AND** signature is verified using `JWT_SECRET`
- **AND** expiration (`exp` claim) is checked
- **AND** if validation fails, response status is 401 Unauthorized

#### Scenario: Internal key authentication (INTERNAL_ID provided)

- **WHEN** POST request is made to `/api/funk/<function-name>`
- **AND** `INTERNAL_ID` header is provided (or `Authorization: Bearer <internal-key>` with internal key)
- **THEN** internal key is validated against internal key pool
- **AND** key must be locked (currently in use by a running function)
- **AND** JWT validation is skipped
- **AND** request fails with 401 Unauthorized if internal key is missing, invalid, or unlocked
- **NOTE**: This allows any function to be called by other functions using internal keys, regardless of function properties

#### Scenario: Authentication method selection

- **WHEN** POST request is made to `/api/funk/<function-name>`
- **AND** authentication is enabled
- **THEN** authentication method is determined by request context:
  - If `INTERNAL_ID` header is present → validate internal key
  - If `INTERNAL_ID` header is absent → require JWT authentication
- **AND** request fails with 401 Unauthorized if authentication fails
- **NOTE**: Functions are not marked as "internal" or "user-facing" - they can be called in either context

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

