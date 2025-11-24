## MODIFIED Requirements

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

