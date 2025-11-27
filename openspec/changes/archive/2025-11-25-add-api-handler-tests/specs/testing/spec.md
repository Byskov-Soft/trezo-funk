## ADDED Requirements

### Requirement: API Handler Unit Tests

The application SHALL have unit tests for all HTTP API handlers that validate HTTP request/response behavior, status codes, headers, and error handling.

#### Scenario: Health handler tests

- **WHEN** health handler tests are run
- **THEN** Health handler is tested to return 200 OK with database status "connected" when database ping succeeds
- **AND** Health handler is tested to return 200 OK with database status "disconnected" when database ping fails
- **AND** Health handler is tested to set Content-Type header to application/json
- **AND** Health handler is tested to return valid JSON response body with status and database fields
- **AND** Health handler is tested to handle context timeout correctly

#### Scenario: Test handler tests

- **WHEN** test handler tests are run
- **THEN** Test handler is tested to return 200 OK with script output when script executes successfully
- **AND** Test handler is tested to create script file when it doesn't exist
- **AND** Test handler is tested to use existing script file when it already exists
- **AND** Test handler is tested to return 500 Internal Server Error when script creation fails
- **AND** Test handler is tested to return 500 Internal Server Error when script execution fails
- **AND** Test handler is tested to set Content-Type header to text/plain

#### Scenario: Deploy handler tests

- **WHEN** deploy handler tests are run
- **THEN** Deploy handler is tested to return 201 Created for new function deployment
- **AND** Deploy handler is tested to return 200 OK for function update (IsUpdate=true)
- **AND** Deploy handler is tested to return response body with correct JSON structure containing function metadata
- **AND** Deploy handler is tested to set Content-Type header to application/json
- **AND** Deploy handler is tested to return 400 Bad Request for parse errors
- **AND** Deploy handler is tested to return 400 Bad Request for validation errors
- **AND** Deploy handler is tested to return 500 Internal Server Error for database errors
- **AND** Deploy handler is tested to return error response with JSON error message
- **AND** Deploy handler is tested to handle context timeout correctly

#### Scenario: Funk handler tests

- **WHEN** funk handler tests are run
- **THEN** Funk handler is tested to return 200 OK with JSON output for successful execution
- **AND** Funk handler is tested to set Content-Type header to application/json
- **AND** Funk handler is tested to return 404 Not Found for non-existent function
- **AND** Funk handler is tested to return 400 Bad Request for invalid JSON request body
- **AND** Funk handler is tested to return 400 Bad Request when "data" field is missing
- **AND** Funk handler is tested to return 400 Bad Request when function name is empty
- **AND** Funk handler is tested to return 500 Internal Server Error for execution errors
- **AND** Funk handler is tested to return error response with JSON error message
- **AND** Funk handler is tested to handle request size limit correctly (100 MB max)
- **AND** Funk handler is tested to handle context timeout correctly

#### Scenario: API handler test infrastructure

- **WHEN** API handler tests are examined
- **THEN** tests use httptest package for HTTP request/response testing
- **AND** tests mock service layer dependencies using interfaces (deployer, runner)
- **AND** tests validate HTTP status codes match expected values
- **AND** tests validate Content-Type headers are set correctly
- **AND** tests validate response body format (JSON structure, error messages)
- **AND** tests validate error response mapping (service errors to HTTP status codes)
- **AND** tests follow table-driven test patterns where appropriate
- **AND** tests use subtests for better organization

