# testing Specification

## Purpose
TBD - created by archiving change add-config-database-foundation-tests. Update Purpose after archive.
## Requirements
### Requirement: Unit Test Infrastructure

The application SHALL provide unit testing infrastructure for testing individual components in isolation.

#### Scenario: Testing dependencies

- **WHEN** testing dependencies are examined
- **THEN** standard Go testing package is used
- **AND** database mocking library (pgxmock or similar) is available for unit tests
- **AND** test helper utilities are available for common test patterns

#### Scenario: Test file organization

- **WHEN** test files are examined
- **THEN** test files follow Go conventions (`*_test.go` in same package)
- **AND** test functions use `TestXxx` naming pattern
- **AND** table-driven tests are used for multiple scenarios
- **AND** subtests (`t.Run()`) are used for better organization

### Requirement: Configuration Unit Tests

The application SHALL have unit tests for configuration loading and validation.

#### Scenario: Configuration loading tests

- **WHEN** configuration tests are run
- **THEN** `Load()` is tested with all environment variables set
- **AND** `Load()` is tested with missing environment variables (verifies defaults)
- **AND** `Load()` is tested with invalid integer values (verifies default fallback)
- **AND** `Load()` is tested with invalid duration values (verifies default fallback)

#### Scenario: Configuration validation tests

- **WHEN** configuration validation tests are run
- **THEN** `Validate()` is tested with all required fields present (succeeds)
- **AND** `Validate()` is tested with missing DB_USER (returns error)
- **AND** `Validate()` is tested with missing DB_PASSWORD (returns error)
- **AND** `Validate()` is tested with missing DB_NAME (returns error)

#### Scenario: Configuration helper function tests

- **WHEN** configuration helper function tests are run
- **THEN** `getEnvOrDefault()` is tested with value present and missing
- **AND** `getEnvAsIntOrDefault()` is tested with valid, invalid, and missing values
- **AND** `getEnvAsDurationOrDefault()` is tested with valid, invalid, and missing values

### Requirement: Database Connection Unit Tests

The application SHALL have unit tests for database connection management using mocks.

#### Scenario: Connection pool creation tests

- **WHEN** database connection tests are run
- **THEN** `New()` is tested with valid configuration (mocked successful connection)
- **AND** `New()` is tested with connection retry logic (mocked failures with eventual success)
- **AND** `New()` is tested to return error after max retries (mocked persistent failures)
- **AND** `New()` is tested with invalid connection string (returns error)

#### Scenario: Connection and schema initialization tests

- **WHEN** connection and schema initialization tests are run
- **THEN** `ConnectAndInitializeSchema()` is tested with successful connection and schema init (mocked)
- **AND** `ConnectAndInitializeSchema()` is tested with connection failure (returns connection error)
- **AND** `ConnectAndInitializeSchema()` is tested with schema initialization failure (returns schema error)
- **AND** `ConnectAndInitializeSchema()` closes connection pool on schema initialization failure

#### Scenario: Connection health check tests

- **WHEN** connection health check tests are run
- **THEN** `Ping()` is tested with active connection (mocked, succeeds)
- **AND** `Ping()` is tested with failed connection (mocked, returns error)

#### Scenario: Connection cleanup tests

- **WHEN** connection cleanup tests are run
- **THEN** `Close()` is tested to properly close connection pool (mocked)
- **AND** `Close()` is tested to handle nil pool gracefully (no panic)

### Requirement: Database Schema Unit Tests

The application SHALL have unit tests for database schema initialization using mocks.

#### Scenario: Schema table creation tests

- **WHEN** schema initialization tests are run
- **THEN** `InitializeSchema()` is tested to create function table (mocked)
- **AND** `InitializeSchema()` is tested to create environment table (mocked)
- **AND** `InitializeSchema()` is tested to create all required indexes (mocked)

#### Scenario: Schema idempotency tests

- **WHEN** schema idempotency tests are run
- **THEN** `InitializeSchema()` is tested to be idempotent (can run multiple times without error)

#### Scenario: Schema error handling tests

- **WHEN** schema error handling tests are run
- **THEN** `InitializeSchema()` is tested to return error on table creation failure (mocked)
- **AND** `InitializeSchema()` is tested to return error on index creation failure (mocked)

### Requirement: Unit Test Isolation

Unit tests SHALL be isolated from external dependencies and integration test infrastructure.

#### Scenario: No integration test dependencies

- **WHEN** unit tests are examined
- **THEN** unit tests do not require real database connections
- **AND** unit tests do not include database setup/teardown logic
- **AND** unit tests use mocks for database dependencies
- **AND** unit tests can run without docker-compose or external services
- **AND** service layer unit tests use database interfaces for dependency injection

#### Scenario: Mock usage

- **WHEN** database-related unit tests are examined
- **THEN** database operations are mocked using pgxmock or similar
- **AND** connection pool creation is mocked
- **AND** SQL execution is mocked
- **AND** no actual database queries are executed
- **AND** service layer tests use mock implementations of database interfaces (`FunctionUpserter`, `FunctionRepository`)

#### Scenario: Service layer unit testing

- **WHEN** service layer unit tests are examined
- **THEN** `DeploymentService` tests use mock `FunctionUpserter` implementations
- **AND** `FunctionRunner` tests use mock `FunctionRepository` implementations
- **AND** service tests do not require real database connections
- **AND** service tests can verify business logic independently of database implementation

### Requirement: Database Query Layer Unit Tests

The application SHALL have unit tests for database query operations using mocks.

#### Scenario: UpsertFunction insert tests

- **WHEN** UpsertFunction tests are run
- **THEN** `UpsertFunction()` is tested to insert new function successfully (mocked)
- **AND** `UpsertFunction()` is tested to return IsUpdate=false for new function
- **AND** `UpsertFunction()` is tested to handle empty environment variables map correctly
- **AND** tests exercise actual `DB.UpsertFunction()` method with mock pool (not just SQL patterns)

#### Scenario: UpsertFunction update tests

- **WHEN** UpsertFunction update tests are run
- **THEN** `UpsertFunction()` is tested to update existing function with same name (mocked)
- **AND** `UpsertFunction()` is tested to return IsUpdate=true for existing function
- **AND** `UpsertFunction()` is tested to replace all existing environment variables on update
- **AND** tests exercise actual `DB.UpsertFunction()` method with mock pool (not just SQL patterns)

#### Scenario: UpsertFunction environment variable tests

- **WHEN** UpsertFunction environment variable tests are run
- **THEN** `UpsertFunction()` is tested to insert environment variables correctly (mocked)
- **AND** `UpsertFunction()` is tested to delete old environment variables before inserting new ones on update
- **AND** `UpsertFunction()` is tested to handle multiple environment variables correctly
- **AND** tests exercise actual `DB.UpsertFunction()` method with mock pool (not just SQL patterns)

#### Scenario: UpsertFunction transaction tests

- **WHEN** UpsertFunction transaction tests are run
- **THEN** `UpsertFunction()` is tested to roll back transaction on any error (mocked)
- **AND** `UpsertFunction()` is tested to commit transaction on success (mocked)
- **AND** `UpsertFunction()` is tested to handle connection failures during transaction
- **AND** tests exercise actual `DB.UpsertFunction()` method with mock pool to validate transaction logic

#### Scenario: GetFunctionMetadata tests

- **WHEN** GetFunctionMetadata tests are run
- **THEN** `GetFunctionMetadata()` is tested to return correct metadata for existing function (mocked)
- **AND** `GetFunctionMetadata()` is tested to return error for non-existent function
- **AND** `GetFunctionMetadata()` is tested to return error on query failure (mocked)
- **AND** tests exercise actual `DB.GetFunctionMetadata()` method with mock pool (not just SQL patterns)

#### Scenario: GetFunctionBinary tests

- **WHEN** GetFunctionBinary tests are run
- **THEN** `GetFunctionBinary()` is tested to retrieve binary data correctly (mocked)
- **AND** `GetFunctionBinary()` is tested to return error for non-existent function
- **AND** `GetFunctionBinary()` is tested to return error on query failure (mocked)
- **AND** tests exercise actual `DB.GetFunctionBinary()` method with mock pool (not just SQL patterns)

#### Scenario: GetFunctionEnvVars tests

- **WHEN** GetFunctionEnvVars tests are run
- **THEN** `GetFunctionEnvVars()` is tested to return all environment variables (mocked)
- **AND** `GetFunctionEnvVars()` is tested to return empty map when no env vars exist
- **AND** `GetFunctionEnvVars()` is tested to return error on query failure (mocked)
- **AND** tests exercise actual `DB.GetFunctionEnvVars()` method with mock pool (not just SQL patterns)

#### Scenario: Query layer test isolation

- **WHEN** query layer unit tests are examined
- **THEN** tests use pgxmock for mocking database operations
- **AND** tests do not require real database connections
- **AND** tests follow table-driven test patterns where appropriate
- **AND** tests use subtests for better organization
- **AND** tests can exercise actual `DB` methods through `DBPool` interface with mocks
- **AND** both SQL pattern tests and method-level tests are present (complementary approaches)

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

