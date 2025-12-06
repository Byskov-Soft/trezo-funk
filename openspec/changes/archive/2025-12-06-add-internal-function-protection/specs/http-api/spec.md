## MODIFIED Requirements

### Requirement: Funk Execution Endpoint

The application SHALL provide a POST endpoint at `/api/funk/<function-name>` for executing deployed functions by name.

#### Scenario: Authentication required

- **WHEN** POST request is made to `/api/funk/<function-name>`
- **AND** authentication is enabled
- **AND** function is not marked as internal (does not have `INTERNAL=true` in environment variables)
- **THEN** request must include valid `Authorization: Bearer <key>` header
- **AND** request fails with 401 Unauthorized if authentication fails

#### Scenario: Internal function requires internal key

- **WHEN** POST request is made to `/api/funk/<function-name>`
- **AND** function has `INTERNAL=true` in its stored environment variables
- **THEN** request must include `INTERNAL_KEY` header or `Authorization: Bearer <internal-key>` header
- **AND** provided key must match a locked key in the internal key pool
- **AND** if key is missing, request fails with 401 Unauthorized
- **AND** if key is invalid (not in pool or unlocked), request fails with 401 Unauthorized
- **AND** if key is valid (locked in pool), key is removed from pool and replaced with new unlocked key (maintaining pool size)
- **AND** function execution proceeds

#### Scenario: Internal function rejects API key

- **WHEN** POST request is made to `/api/funk/<function-name>`
- **AND** function has `INTERNAL=true` in its stored environment variables
- **AND** request includes `Authorization: Bearer <api-key>` header (management API key)
- **AND** API key does not match any locked key in the internal key pool
- **THEN** request fails with 401 Unauthorized
- **AND** response body contains JSON error message indicating invalid internal key

#### Scenario: Internal function rejects JWT token

- **WHEN** POST request is made to `/api/funk/<function-name>`
- **AND** function has `INTERNAL=true` in its stored environment variables
- **AND** request includes JWT token in `Authorization` header
- **AND** JWT token does not match any locked key in the internal key pool
- **THEN** request fails with 401 Unauthorized
- **AND** response body contains JSON error message indicating invalid internal key

#### Scenario: Internal key validation checks locked state

- **WHEN** POST request is made to `/api/funk/<function-name>`
- **AND** function has `INTERNAL=true` in its stored environment variables
- **AND** request includes `INTERNAL_KEY` header with a key that exists in pool but is unlocked
- **THEN** request fails with 401 Unauthorized
- **AND** response body contains JSON error message indicating invalid internal key
- **AND** unlocked keys are rejected as suspicious (may have been leaked or stolen)

#### Scenario: Internal function rejects keys not in pool

- **WHEN** POST request is made to `/api/funk/<function-name>`
- **AND** function has `INTERNAL=true` in its stored environment variables
- **AND** request includes `INTERNAL_KEY` header with a key that does not exist in the pool
- **THEN** request fails with 401 Unauthorized
- **AND** response body contains JSON error message indicating invalid internal key
- **AND** keys not in pool (including JWT tokens and API keys) are rejected

#### Scenario: Successful function execution

- **WHEN** POST request is made to `/api/funk/<function-name>` with a valid function name that exists in the database
- **AND** request body contains valid JSON with a "data" field containing the payload
- **AND** function is not marked as internal OR function is internal and valid internal key is provided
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
- **AND** binary is executed with environment variables available and JSON file path as argument (e.g., `VAR1=VALUE1 VAR2=VALUE2 INTERNAL_KEY=<key> <binary> /tmp/trezo-funk/<id>-<update-time>.json`)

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

