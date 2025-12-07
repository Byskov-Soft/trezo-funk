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
- **AND** `Validate()` is tested with missing FUNK_DB_USER (returns error)
- **AND** `Validate()` is tested with missing FUNK_DB_PASSWORD (returns error)
- **AND** `Validate()` is tested with missing FUNK_DB_NAME (returns error)

#### Scenario: Configuration helper function tests

- **WHEN** configuration helper function tests are run
- **THEN** `getEnvOrDefault()` is tested with value present and missing
- **AND** `getEnvAsIntOrDefault()` is tested with valid, invalid, and missing values
- **AND** `getEnvAsDurationOrDefault()` is tested with valid, invalid, and missing values

### Requirement: Unit Test Isolation

Unit tests SHALL be isolated from external dependencies where appropriate, with clear documentation of what is mocked and what is real.

#### Scenario: No integration test dependencies

- **WHEN** tests are examined
- **THEN** database package tests (`internal/database/*_test.go`) use real database connections
- **AND** API handler tests use mocked database (via `pgxmock`) and real HTTP (via `httptest`)
- **AND** service layer tests use mocked database interfaces and real file operations
- **AND** all tests run via `test-integration.sh` which provides database infrastructure

#### Scenario: Mock usage

- **WHEN** database-related tests are examined (excluding `internal/database` package)
- **THEN** database operations are mocked using pgxmock
- **AND** connection pool creation is mocked
- **AND** SQL execution is mocked
- **AND** no actual database queries are executed
- **AND** service layer tests use mock implementations of database interfaces (`FunctionUpserter`, `FunctionRepository`)

#### Scenario: Service layer testing

- **WHEN** service layer tests are examined
- **THEN** `DeploymentService` tests use mock `FunctionUpserter` implementations
- **AND** `FunctionRunner` tests use mock `FunctionRepository` implementations
- **AND** service tests use real file system operations
- **AND** service tests can verify business logic independently of database implementation

### Requirement: Database Query Layer Unit Tests

The application SHALL have tests for database query operations. Database package tests use real database connections, while other tests use mocks.

#### Scenario: UpsertFunction insert tests

- **WHEN** UpsertFunction tests are run
- **THEN** `UpsertFunction()` is tested to insert new function successfully
- **AND** `UpsertFunction()` is tested to return IsUpdate=false for new function
- **AND** `UpsertFunction()` is tested to handle empty environment variables map correctly
- **AND** tests exercise actual `DB.UpsertFunction()` method (with real database for database package tests, with mock pool for other tests)
- **AND** tests are located in `internal/database/query_test.go`

#### Scenario: UpsertFunction update tests

- **WHEN** UpsertFunction update tests are run
- **THEN** `UpsertFunction()` is tested to update existing function with same name
- **AND** `UpsertFunction()` is tested to return IsUpdate=true for existing function
- **AND** `UpsertFunction()` is tested to replace all existing environment variables on update
- **AND** tests exercise actual `DB.UpsertFunction()` method (with real database for database package tests, with mock pool for other tests)
- **AND** tests are located in `internal/database/query_test.go`

#### Scenario: UpsertFunction transaction tests

- **WHEN** UpsertFunction transaction tests are run
- **THEN** `UpsertFunction()` is tested to handle empty environment variables correctly
- **AND** `UpsertFunction()` is tested to verify transaction atomicity (function + environment variables)
- **AND** tests verify all operations succeed or all fail together
- **AND** tests are located in `internal/database/query_test.go`

#### Scenario: GetFunctionMetadata tests

- **WHEN** GetFunctionMetadata tests are run
- **THEN** `GetFunctionMetadata()` is tested to retrieve metadata for existing function
- **AND** `GetFunctionMetadata()` is tested to return error for non-existent function
- **AND** tests verify ID and UpdatedAt fields are returned correctly
- **AND** tests are located in `internal/database/query_test.go`

#### Scenario: GetFunctionBinary tests

- **WHEN** GetFunctionBinary tests are run
- **THEN** `GetFunctionBinary()` is tested to retrieve binary for existing function
- **AND** `GetFunctionBinary()` is tested to return error for non-existent function
- **AND** tests verify binary data is returned correctly
- **AND** tests are located in `internal/database/query_test.go`

#### Scenario: GetFunctionEnvVars tests

- **WHEN** GetFunctionEnvVars tests are run
- **THEN** `GetFunctionEnvVars()` is tested to retrieve multiple environment variables
- **AND** `GetFunctionEnvVars()` is tested to return empty map when no variables exist
- **AND** tests verify all key-value pairs are returned correctly
- **AND** tests are located in `internal/database/query_test.go`

#### Scenario: DeleteFunction tests

- **WHEN** DeleteFunction tests are run
- **THEN** `DeleteFunction()` is tested to delete existing function and return its ID
- **AND** `DeleteFunction()` is tested to return 0 for non-existent function (idempotent)
- **AND** `DeleteFunction()` is tested to verify CASCADE deletion of environment variables
- **AND** `DeleteFunction()` is tested to verify only specified function is deleted when multiple exist
- **AND** tests are located in `internal/database/query_test.go`

#### Scenario: Database integration tests

- **WHEN** database integration tests are run
- **THEN** tests verify foreign key CASCADE delete behavior
- **AND** tests verify data consistency across function and environment tables
- **AND** tests use real database connections via test-integration.sh
- **AND** tests are located in `internal/database/query_test.go`

### Requirement: API Handler Unit Tests

The application SHALL have tests for all HTTP API handlers that validate HTTP request/response behavior, status codes, headers, and error handling.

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
- **THEN** tests use httptest package for HTTP request/response testing (real HTTP, not mocked)
- **AND** tests mock database dependencies using pgxmock
- **AND** tests validate HTTP status codes match expected values
- **AND** tests validate Content-Type headers are set correctly
- **AND** tests validate response body format (JSON structure, error messages)
- **AND** tests validate error response mapping (service errors to HTTP status codes)
- **AND** tests follow table-driven test patterns where appropriate
- **AND** tests use subtests for better organization

### Requirement: Integration Test Infrastructure

The system SHALL provide integration testing infrastructure for testing database code against a real PostgreSQL instance.

#### Scenario: Running integration tests for database code

- **WHEN** developer runs test command
- **THEN** system starts PostgreSQL using `docker-compose-test.yml`
- **AND** system waits for database healthcheck to pass
- **AND** system creates fresh database schema for tests
- **AND** system runs all Go tests against real database
- **AND** system tears down test environment after completion

#### Scenario: Database setup and teardown

- **WHEN** tests start
- **THEN** system creates clean database schema using `InitializeSchema()`
- **AND** system ensures test data isolation between test runs
- **WHEN** tests complete
- **THEN** orchestration script stops containers with `docker-compose -f docker-compose-test.yml down`
- **AND** orchestration script removes volumes with `docker volume rm trezo-funk_postgres_test_data`

### Requirement: Integration Test Orchestration

The system SHALL provide orchestration scripts for managing test environment lifecycle using Docker commands.

#### Scenario: Test environment management

- **WHEN** test script starts
- **THEN** script in `/bin/test-integration.sh` starts test environment
- **AND** script handles container startup with healthcheck validation
- **AND** script provides cleanup on exit (trap signals)
- **WHEN** test script finishes
- **THEN** script removes containers and volumes to ensure clean state

### Requirement: Integration Test File Organization

The system SHALL organize test files following Go conventions without build tag separation.

#### Scenario: Test file structure

- **WHEN** tests are organized
- **THEN** test files are placed alongside source files with `_test.go` suffix (no `_integration` suffix)
- **AND** test files do not use `//go:build integration` build tags
- **AND** test data files are placed in `testdata/` directories within packages
- **AND** setup files for database operations are in `testdata/` with `.sql` extension

#### Scenario: Test data management

- **WHEN** tests require test data
- **THEN** test data files are stored in `testdata/` directories
- **AND** database schema files use `.sql` extension in `testdata/`
- **AND** test data is isolated between test runs using transactions or cleanup

#### Scenario: Test orchestration

- **WHEN** tests are executed
- **THEN** orchestration scripts are located in `/bin/` directory
- **AND** Taskfile provides single `test` command to trigger test runner
- **AND** test environment is isolated from development database

### Requirement: Integration Test Extensibility

The integration test infrastructure SHALL support extending tests to new modules without major changes.

#### Scenario: Adding integration tests for new modules

- **WHEN** new module requires integration testing
- **THEN** integration test runner supports running tests for other modules
- **AND** orchestration logic remains unchanged
- **AND** documentation guides contributors on adding new integration tests

### Requirement: Integration Test Documentation

The integration test workflow SHALL be documented for contributors.

#### Scenario: Understanding integration test setup

- **WHEN** contributor needs to run integration tests
- **THEN** documentation explains test environment setup
- **AND** documentation explains database create/teardown requirements
- **AND** documentation provides examples for adding new integration tests

### Requirement: Initial Integration Test Scope

The initial implementation SHALL focus on integration testing for the database connection and schema initialization layer.

#### Scenario: Database connection integration tests

- **WHEN** initial integration tests are implemented
- **THEN** tests focus on `internal/database/database.go` connection functionality
- **AND** tests validate real PostgreSQL connection using `New()` function
- **AND** tests verify `ConnectAndInitializeSchema()` with real database
- **AND** tests validate `Ping()` healthcheck functionality
- **AND** tests ensure proper connection cleanup with `Close()`

#### Scenario: Database schema integration tests

- **WHEN** initial integration tests are implemented
- **THEN** tests focus on `internal/database/schema.go` schema functionality
- **AND** tests validate `InitializeSchema()` creates tables correctly
- **AND** tests verify schema idempotency (can run multiple times)
- **AND** tests confirm table creation matches expected structure
- **AND** tests use real database to verify SQL execution

### Requirement: Database Query Operation Integration Tests

The system SHALL provide integration tests for database query operations that validate query execution against a real PostgreSQL database.

#### Scenario: UpsertFunction integration tests

- **WHEN** integration tests for `UpsertFunction()` are implemented
- **THEN** tests validate inserting new function with environment variables against real database
- **AND** tests validate updating existing function (replacing binary, description, and environment variables)
- **AND** tests validate transaction rollback behavior when errors occur
- **AND** tests validate handling of empty environment variables map
- **AND** tests verify foreign key constraints between function and environment tables

#### Scenario: GetFunctionMetadata integration tests

- **WHEN** integration tests for `GetFunctionMetadata()` are implemented
- **THEN** tests validate retrieving metadata for existing function against real database
- **AND** tests validate error handling for non-existent function
- **AND** tests verify returned metadata (ID, updated_at) matches database state

#### Scenario: GetFunctionBinary integration tests

- **WHEN** integration tests for `GetFunctionBinary()` are implemented
- **THEN** tests validate retrieving binary data for existing function against real database
- **AND** tests validate error handling for non-existent function
- **AND** tests verify returned binary data matches stored data

#### Scenario: GetFunctionEnvVars integration tests

- **WHEN** integration tests for `GetFunctionEnvVars()` are implemented
- **THEN** tests validate retrieving multiple environment variables for function against real database
- **AND** tests validate returning empty map when no environment variables exist
- **AND** tests verify returned environment variables match stored data

#### Scenario: Transaction and data consistency validation

- **WHEN** integration tests for query operations are implemented
- **THEN** tests validate transaction atomicity (all operations succeed or all fail)
- **AND** tests validate data consistency across related tables (function and environment)
- **AND** tests validate foreign key CASCADE delete behavior
- **AND** tests use database transactions for test data isolation

### Requirement: Unified Test Execution

The system SHALL provide a single test execution path that runs all tests against a real database infrastructure.

#### Scenario: Running all tests

- **WHEN** developer runs test command
- **THEN** Taskfile provides single `test` task
- **AND** `test` task executes `./bin/test-integration.sh`
- **AND** all tests run against real PostgreSQL instance provided by test infrastructure
- **AND** no separate unit test command exists

#### Scenario: Test command consistency

- **WHEN** developer examines Taskfile
- **THEN** only `test` task exists (no `test:integration` task)
- **AND** `test` task always requires database infrastructure
- **AND** test execution is consistent across all test files

### Requirement: Test Mocking Documentation

All test files SHALL include documentation comments at the top explaining what dependencies are mocked and what are real.

#### Scenario: Database package test documentation

- **WHEN** database package test files are examined (`internal/database/*_test.go`)
- **THEN** files include comment documenting real database usage
- **AND** comment explains that database connections are real (not mocked)
- **AND** comment explains that tests require database infrastructure via `test-integration.sh`

#### Scenario: API handler test documentation

- **WHEN** API handler test files are examined (`internal/server/api/*_test.go`)
- **THEN** files include comment documenting mocking strategy
- **AND** comment explains that database is mocked (using `pgxmock`)
- **AND** comment explains that HTTP is real (using `httptest` for isolated HTTP testing)
- **AND** comment explains that file operations are real (when applicable)

#### Scenario: Service layer test documentation

- **WHEN** service layer test files are examined (`internal/server/service/*/*_test.go`)
- **THEN** files include comment documenting mocking strategy
- **AND** comment explains that database is mocked (using mock interfaces)
- **AND** comment explains that file operations are real
- **AND** comment explains that HTTP requests are mocked (when applicable)

#### Scenario: Configuration test documentation

- **WHEN** configuration test files are examined (`internal/config/*_test.go`)
- **THEN** files include comment documenting that no mocking is needed
- **AND** comment explains that tests are pure unit tests with no external dependencies

### Requirement: Deletion Handler Tests with Real Filesystem

The application SHALL provide unit tests for the deletion HTTP handler that use real filesystem operations while mocking database and HTTP layers.

#### Scenario: Test structure follows funk_test.go pattern

- **WHEN** deletion handler tests are implemented
- **THEN** tests use httptest for HTTP request/response testing
- **AND** tests use pgxmock for database mocking
- **AND** tests use real temporary files and directories for filesystem operations
- **AND** tests follow the same mocking strategy as funk_test.go

#### Scenario: Test successful deletion with real file cleanup

- **WHEN** testing successful function deletion
- **THEN** test creates real temporary binary and JSON files in test directory
- **AND** test mocks database to return function ID and successful deletion
- **AND** test verifies files are actually deleted from filesystem
- **AND** test uses t.TempDir() for automatic cleanup
- **AND** test returns 200 OK with empty body

#### Scenario: Test idempotent deletion behavior

- **WHEN** testing deletion of non-existent function
- **THEN** test mocks database to indicate function doesn't exist
- **AND** test verifies no filesystem operations are attempted
- **AND** test returns 200 OK with empty body
- **AND** test verifies idempotent behavior

#### Scenario: Test filesystem cleanup with multiple files

- **WHEN** testing deletion with multiple cached files
- **THEN** test creates multiple binary files matching pattern `/tmp/trezo-funk/<id>-*`
- **AND** test creates multiple JSON files matching pattern `/tmp/trezo-funk/<id>-*.json`
- **AND** test mocks database to return function ID
- **AND** test verifies all matching files are deleted
- **AND** test verifies files for other function IDs are not affected

#### Scenario: Test filesystem cleanup failure handling

- **WHEN** testing deletion with filesystem cleanup failure
- **THEN** test mocks database to succeed
- **AND** test simulates filesystem error (e.g., permission denied)
- **AND** test verifies 200 OK is still returned
- **AND** test verifies error is logged but doesn't fail request

#### Scenario: Test database error handling

- **WHEN** testing deletion with database error
- **THEN** test mocks database to return error
- **AND** test verifies 500 Internal Server Error is returned
- **AND** test verifies error response contains JSON error message
- **AND** test verifies no filesystem cleanup is attempted

#### Scenario: Test function name extraction from URL

- **WHEN** testing DELETE request to `/api/funk/<function-name>`
- **THEN** test uses chi.RouteContext to set URL parameter
- **AND** test verifies function name is correctly extracted
- **AND** test verifies empty function name returns 400 Bad Request

#### Scenario: Test Content-Type header

- **WHEN** testing error responses
- **THEN** test verifies Content-Type is application/json
- **AND** test verifies error response body is valid JSON
- **AND** test verifies error response contains error message field

### Requirement: Deletion Service Tests

The application SHALL provide unit tests for the deletion service that verify business logic with mocked database.

#### Scenario: Service unit tests with mocked database

- **WHEN** deletion service tests are implemented
- **THEN** tests mock FunctionDeleter interface
- **AND** tests verify service calls database with correct parameters
- **AND** tests verify service returns structured results
- **AND** tests verify error handling and propagation

#### Scenario: Filesystem cleanup logic tests

- **WHEN** testing filesystem cleanup in service
- **THEN** tests use real temporary files to verify cleanup logic
- **AND** tests verify glob pattern matching works correctly
- **AND** tests verify only files for specified function ID are deleted
- **AND** tests verify cleanup handles missing files gracefully

### Requirement: Database Deletion Tests

The application SHALL provide tests for the DeleteFunction database operation following existing test patterns.

#### Scenario: Unit tests with pgxmock

- **WHEN** DeleteFunction unit tests are implemented
- **THEN** tests use pgxmock to mock database queries
- **AND** tests verify correct SQL statements are executed
- **AND** tests verify function ID is returned
- **AND** tests verify error handling

#### Scenario: Integration tests with real database

- **WHEN** DeleteFunction integration tests are implemented
- **THEN** tests use real PostgreSQL database
- **AND** tests verify CASCADE delete of environment variables
- **AND** tests verify transactional behavior
- **AND** tests verify idempotent deletion (deleting non-existent function)
- **AND** tests follow patterns from query_test.go

### Requirement: Query Package Test Organization

The application SHALL organize database query tests in the query package with clear documentation of test dependencies.

#### Scenario: Query test file location

- **WHEN** query test files are examined
- **THEN** query integration tests are located in `internal/database/query_test.go`
- **AND** tests use package `query` declaration
- **AND** tests import parent `database` package for DB type and test helpers
- **AND** tests follow same patterns as original query_test.go

#### Scenario: Query test imports

- **WHEN** query test imports are examined
- **THEN** tests import `trezo-funk/internal/database` for DB type and connection setup
- **AND** tests import standard library packages (context, testing, time)
- **AND** tests use `setupTestDB()` helper from database package or define locally
- **AND** tests maintain same mocking strategy documentation as before refactoring

### Requirement: End-to-End Test Infrastructure

The system SHALL provide end-to-end testing infrastructure that validates the complete system (database + server) by making real HTTP requests to a running server instance.

#### Scenario: E2E test orchestration script

- **WHEN** e2e tests are executed
- **THEN** script `bin/test-e2e.sh` starts all services from `docker-compose-test.yml` (database, builder, server)
- **AND** script waits for database healthcheck to pass
- **AND** script waits for server to be ready (checks `/health` endpoint)
- **AND** script sets environment variables for tests (FUNK_DB_HOST, FUNK_DB_PORT, FUNK_DB_USER, FUNK_DB_PASSWORD, FUNK_DB_NAME)
- **AND** script runs e2e tests with `go test` command
- **AND** script cleans up containers and volumes on exit (handles EXIT, INT, TERM signals)

#### Scenario: E2E test environment setup

- **WHEN** e2e test script starts
- **THEN** test database service (`trezo-funk-postgres-test`) is started
- **AND** test builder service (`trezo-funk-test-builder`) builds server binary
- **AND** test server service (`trezo-funk-test-server`) runs on port 8081
- **AND** all services are connected via test network
- **AND** server connects to test database using environment variables

#### Scenario: E2E test file organization

- **WHEN** e2e test files are examined
- **THEN** e2e tests are located in `e2e-tests/` directory at project root
- **AND** test files follow Go conventions (`*_test.go` suffix)
- **AND** test functions use `TestXxx` naming pattern
- **AND** tests make real HTTP requests to `http://localhost:8081`
- **AND** tests use real database connections for verification

### Requirement: Deploy Endpoint E2E Test

The system SHALL provide an end-to-end test for the deploy endpoint that validates the complete request flow from HTTP request through database storage to HTTP response.

#### Scenario: Deploy new function e2e test

- **WHEN** e2e test for deploy endpoint is executed
- **THEN** test makes real HTTP POST request to `http://localhost:8081/api/deploy`
- **AND** test creates multipart form with function name, description, binary file, and environment variables
- **AND** test verifies response status is 201 Created
- **AND** test verifies response Content-Type is application/json
- **AND** test verifies response JSON contains function metadata (id, name, description, created_at, updated_at, is_update=false)
- **AND** test queries database directly to verify function is stored with correct name and description
- **AND** test queries database to verify binary data is stored correctly
- **AND** test queries database to verify environment variables are stored correctly

#### Scenario: Deploy update function e2e test

- **WHEN** e2e test deploys function with same name twice
- **THEN** first deployment returns 201 Created with is_update=false
- **AND** second deployment returns 200 OK with is_update=true
- **AND** test verifies updated_at timestamp changes on second deployment
- **AND** test verifies function binary is replaced in database
- **AND** test verifies environment variables are replaced (old vars removed, new vars added)

#### Scenario: E2E test cleanup

- **WHEN** e2e test script completes (success or failure)
- **THEN** script stops all containers with `docker-compose -f docker-compose-test.yml down`
- **AND** script removes test volume `trezo-funk_postgres_test_data`
- **AND** script ensures clean state for next test run

### Requirement: Funk Execution Endpoint E2E Test

The system SHALL provide an end-to-end test for the funk execution endpoint that validates the complete request flow from HTTP request through function execution to HTTP response, including verification that both environment variables and input payload are correctly passed to and read by the function.

#### Scenario: Successful function execution with env vars and payload

- **WHEN** e2e test for funk execution endpoint is executed
- **THEN** test deploys a function with environment variables via `POST /api/deploy`
- **AND** test makes real HTTP POST request to `http://localhost:8081/api/funk/<function-name>` with JSON body containing "data" field
- **AND** test verifies response status is 200 OK
- **AND** test verifies response Content-Type is application/json
- **AND** test verifies response JSON is valid JSON
- **AND** test verifies response JSON contains environment variables that were set during deployment
- **AND** test verifies response JSON contains input payload data from request body
- **AND** test verifies function binary was executed with correct environment variables
- **AND** test verifies function received input payload via JSON file argument

#### Scenario: Function not found e2e test

- **WHEN** e2e test executes function that doesn't exist
- **THEN** test makes real HTTP POST request to `http://localhost:8081/api/funk/<non-existent-function>`
- **AND** test verifies response status is 404 Not Found
- **AND** test verifies response Content-Type is application/json
- **AND** test verifies response JSON contains error message indicating function not found

#### Scenario: Missing data field e2e test

- **WHEN** e2e test executes function with request body missing "data" field
- **THEN** test makes real HTTP POST request to `http://localhost:8081/api/funk/<function-name>` with JSON body without "data" field
- **AND** test verifies response status is 400 Bad Request
- **AND** test verifies response Content-Type is application/json
- **AND** test verifies response JSON contains error message indicating "data" field is required

#### Scenario: Invalid JSON request body e2e test

- **WHEN** e2e test executes function with invalid JSON request body
- **THEN** test makes real HTTP POST request to `http://localhost:8081/api/funk/<function-name>` with invalid JSON
- **AND** test verifies response status is 400 Bad Request
- **AND** test verifies response Content-Type is application/json
- **AND** test verifies response JSON contains error message indicating request body must be valid JSON

#### Scenario: Binary caching e2e test

- **WHEN** e2e test executes function twice
- **THEN** test deploys function via `POST /api/deploy`
- **AND** test makes first HTTP POST request to `http://localhost:8081/api/funk/<function-name>`
- **AND** test verifies first execution succeeds
- **AND** test makes second HTTP POST request to same function
- **AND** test verifies second execution succeeds
- **AND** test verifies binary file exists in `/tmp/trezo-funk/` directory
- **AND** test verifies binary is reused (not re-fetched from database) on second execution

### Requirement: Function Deletion Endpoint E2E Test

The system SHALL provide an end-to-end test for the resource deletion endpoint that validates the complete deletion flow from HTTP request through database deletion and filesystem cleanup to HTTP response, including automatic process stopping for running processes.

#### Scenario: Successful function deletion e2e test

- **WHEN** e2e test for deletion endpoint is executed
- **THEN** test deploys a function with environment variables via `POST /api/deploy`
- **AND** test creates cached binary files in `/tmp/trezo-funk/` directory (by executing function or manually creating files)
- **AND** test creates cached JSON files in `/tmp/trezo-funk/` directory
- **AND** test makes real HTTP DELETE request to `http://localhost:8081/api/resource/<function-name>/delete`
- **AND** test verifies response status is 200 OK
- **AND** test verifies response body is empty
- **AND** test queries database directly to verify function record is deleted
- **AND** test queries database directly to verify environment variables are deleted (CASCADE)
- **AND** test verifies cached binary files are deleted from filesystem
- **AND** test verifies cached JSON files are deleted from filesystem

#### Scenario: Idempotent deletion e2e test

- **WHEN** e2e test deletes non-existent function
- **THEN** test makes real HTTP DELETE request to `http://localhost:8081/api/resource/<non-existent-function>/delete`
- **AND** test verifies response status is 200 OK
- **AND** test verifies response body is empty
- **AND** test verifies no error is returned

#### Scenario: Deletion with multiple cached files e2e test

- **WHEN** e2e test deletes function with multiple cached files
- **THEN** test deploys function via `POST /api/deploy`
- **AND** test creates multiple binary files matching pattern `/tmp/trezo-funk/<id>-*`
- **AND** test creates multiple JSON files matching pattern `/tmp/trezo-funk/<id>-*.json`
- **AND** test makes real HTTP DELETE request to `http://localhost:8081/api/resource/<function-name>/delete`
- **AND** test verifies all matching binary files are deleted
- **AND** test verifies all matching JSON files are deleted
- **AND** test verifies files for other function IDs are not affected

#### Scenario: Deletion of running process e2e test

- **WHEN** e2e test deletes a running long-running process
- **THEN** test deploys a function with `PROCESS=true` environment variable via `POST /api/deploy`
- **AND** test verifies process is running (has non-null PID in database)
- **AND** test makes real HTTP DELETE request to `http://localhost:8081/api/resource/<function-name>/delete`
- **AND** test verifies process is stopped before deletion (SIGTERM, then SIGKILL if needed)
- **AND** test verifies PID is cleared from database
- **AND** test verifies function record is deleted from database
- **AND** test verifies all cached files are deleted from filesystem
- **AND** test verifies response status is 200 OK

### Requirement: Process Start Endpoint E2E Test

The system SHALL provide an end-to-end test for the process start endpoint that validates manual process starting for long-running processes.

#### Scenario: Successful process start e2e test

- **WHEN** e2e test for process start endpoint is executed
- **THEN** test deploys a function with `PROCESS=true` environment variable via `POST /api/deploy` (without starting it)
- **AND** test verifies process is not running (PID is NULL or process doesn't exist)
- **AND** test makes real HTTP POST request to `http://localhost:8081/api/process/<function-name>/start`
- **AND** test includes valid `Authorization: Bearer <key>` header
- **AND** test verifies response status is 200 OK
- **AND** test verifies response Content-Type is application/json
- **AND** test verifies response JSON contains process status
- **AND** test queries database directly to verify PID is set
- **AND** test verifies process is actually running (process exists in system)

#### Scenario: Process already running e2e test

- **WHEN** e2e test attempts to start an already running process
- **THEN** test deploys a function with `PROCESS=true` via `POST /api/deploy` (process starts automatically)
- **AND** test verifies process is running (has non-null PID)
- **AND** test makes real HTTP POST request to `http://localhost:8081/api/process/<function-name>/start`
- **AND** test verifies response status is 409 Conflict
- **AND** test verifies response JSON contains error message indicating process is already running

#### Scenario: Function not found e2e test

- **WHEN** e2e test attempts to start process for non-existent function
- **THEN** test makes real HTTP POST request to `http://localhost:8081/api/process/<non-existent-function>/start`
- **AND** test verifies response status is 404 Not Found
- **AND** test verifies response JSON contains error message

#### Scenario: Non-process function e2e test

- **WHEN** e2e test attempts to start process for regular function
- **THEN** test deploys a regular function (without `PROCESS=true`) via `POST /api/deploy`
- **AND** test makes real HTTP POST request to `http://localhost:8081/api/process/<function-name>/start`
- **AND** test verifies response status is 400 Bad Request
- **AND** test verifies response JSON contains error message indicating function is not a process

#### Scenario: Authentication required e2e test

- **WHEN** e2e test makes request without authentication
- **THEN** test makes real HTTP POST request to `http://localhost:8081/api/process/<function-name>/start` without `Authorization` header
- **AND** test verifies response status is 401 Unauthorized
- **AND** test verifies response JSON contains `{"error": "unauthorized"}`

### Requirement: Process Stop Endpoint E2E Test

The system SHALL provide an end-to-end test for the process stop endpoint that validates stopping running long-running processes.

#### Scenario: Successful process stop e2e test

- **WHEN** e2e test for process stop endpoint is executed
- **THEN** test deploys a function with `PROCESS=true` environment variable via `POST /api/deploy` (process starts automatically)
- **AND** test verifies process is running (has non-null PID)
- **AND** test makes real HTTP POST request to `http://localhost:8081/api/process/<function-name>/stop`
- **AND** test includes valid `Authorization: Bearer <key>` header
- **AND** test verifies response status is 200 OK
- **AND** test verifies response Content-Type is application/json
- **AND** test verifies response JSON contains confirmation
- **AND** test queries database directly to verify PID is cleared
- **AND** test verifies restart_count is reset to 0
- **AND** test verifies process is actually stopped (process no longer exists in system)

#### Scenario: Process not running e2e test

- **WHEN** e2e test attempts to stop a non-running process
- **THEN** test deploys a function with `PROCESS=true` via `POST /api/deploy`
- **AND** test stops the process manually or verifies it's not running
- **AND** test makes real HTTP POST request to `http://localhost:8081/api/process/<function-name>/stop`
- **AND** test verifies response status is 200 OK (idempotent)
- **AND** test verifies PID is cleared from database

#### Scenario: Function not found e2e test

- **WHEN** e2e test attempts to stop process for non-existent function
- **THEN** test makes real HTTP POST request to `http://localhost:8081/api/process/<non-existent-function>/stop`
- **AND** test verifies response status is 404 Not Found
- **AND** test verifies response JSON contains error message

#### Scenario: Authentication required e2e test

- **WHEN** e2e test makes request without authentication
- **THEN** test makes real HTTP POST request to `http://localhost:8081/api/process/<function-name>/stop` without `Authorization` header
- **AND** test verifies response status is 401 Unauthorized
- **AND** test verifies response JSON contains `{"error": "unauthorized"}`

### Requirement: Process Disable Endpoint E2E Test

The system SHALL provide an end-to-end test for the process disable endpoint that validates disabling long-running processes so the scheduler ignores them.

#### Scenario: Successful process disable e2e test

- **WHEN** e2e test for process disable endpoint is executed
- **THEN** test deploys a function with `PROCESS=true` environment variable via `POST /api/deploy`
- **AND** test verifies function is a long-running process
- **AND** test makes real HTTP POST request to `http://localhost:8081/api/process/<function-name>/disable`
- **AND** test includes valid `Authorization: Bearer <key>` header
- **AND** test verifies response status is 200 OK
- **AND** test verifies response Content-Type is application/json
- **AND** test verifies response JSON contains confirmation
- **AND** test queries database directly to verify `enabled` column is set to false
- **AND** test verifies if process is running, it continues running but won't be restarted by scheduler if it crashes

#### Scenario: Function not found e2e test

- **WHEN** e2e test attempts to disable process for non-existent function
- **THEN** test makes real HTTP POST request to `http://localhost:8081/api/process/<non-existent-function>/disable`
- **AND** test verifies response status is 404 Not Found
- **AND** test verifies response JSON contains error message

#### Scenario: Non-process function e2e test

- **WHEN** e2e test attempts to disable process for regular function
- **THEN** test deploys a regular function (without `PROCESS=true`) via `POST /api/deploy`
- **AND** test makes real HTTP POST request to `http://localhost:8081/api/process/<function-name>/disable`
- **AND** test verifies response status is 400 Bad Request
- **AND** test verifies response JSON contains error message indicating function is not a process

#### Scenario: Authentication required e2e test

- **WHEN** e2e test makes request without authentication
- **THEN** test makes real HTTP POST request to `http://localhost:8081/api/process/<function-name>/disable` without `Authorization` header
- **AND** test verifies response status is 401 Unauthorized
- **AND** test verifies response JSON contains `{"error": "unauthorized"}`

### Requirement: Process Enable Endpoint E2E Test

The system SHALL provide an end-to-end test for the process enable endpoint that validates enabling disabled long-running processes.

#### Scenario: Successful process enable e2e test

- **WHEN** e2e test for process enable endpoint is executed
- **THEN** test deploys a function with `PROCESS=true` environment variable via `POST /api/deploy`
- **AND** test disables the process via `POST /api/process/<function-name>/disable`
- **AND** test verifies `enabled` column is false in database
- **AND** test makes real HTTP POST request to `http://localhost:8081/api/process/<function-name>/enable`
- **AND** test includes valid `Authorization: Bearer <key>` header
- **AND** test verifies response status is 200 OK
- **AND** test verifies response Content-Type is application/json
- **AND** test verifies response JSON contains confirmation
- **AND** test queries database directly to verify `enabled` column is set to true
- **AND** test verifies scheduler will monitor and restart this process if it crashes

#### Scenario: Function not found e2e test

- **WHEN** e2e test attempts to enable process for non-existent function
- **THEN** test makes real HTTP POST request to `http://localhost:8081/api/process/<non-existent-function>/enable`
- **AND** test verifies response status is 404 Not Found
- **AND** test verifies response JSON contains error message

#### Scenario: Non-process function e2e test

- **WHEN** e2e test attempts to enable process for regular function
- **THEN** test deploys a regular function (without `PROCESS=true`) via `POST /api/deploy`
- **AND** test makes real HTTP POST request to `http://localhost:8081/api/process/<function-name>/enable`
- **AND** test verifies response status is 400 Bad Request
- **AND** test verifies response JSON contains error message indicating function is not a process

#### Scenario: Authentication required e2e test

- **WHEN** e2e test makes request without authentication
- **THEN** test makes real HTTP POST request to `http://localhost:8081/api/process/<function-name>/enable` without `Authorization` header
- **AND** test verifies response status is 401 Unauthorized
- **AND** test verifies response JSON contains `{"error": "unauthorized"}`

### Requirement: Status Overview Endpoint E2E Test

The system SHALL provide an end-to-end test for the status overview endpoint that validates retrieving an overview of all deployed functions and their process status.

#### Scenario: Successful status retrieval with empty deployment e2e test

- **WHEN** e2e test for status endpoint is executed with no functions deployed
- **THEN** test makes real HTTP GET request to `http://localhost:8081/api/status`
- **AND** test includes valid `Authorization: Bearer <key>` header
- **AND** test verifies response status is 200 OK
- **AND** test verifies response Content-Type is application/json
- **AND** test verifies response JSON contains empty array: `{"functions": []}`

#### Scenario: Status retrieval with regular functions e2e test

- **WHEN** e2e test retrieves status with regular functions deployed
- **THEN** test deploys one or more regular functions (without `PROCESS=true`) via `POST /api/deploy`
- **AND** test makes real HTTP GET request to `http://localhost:8081/api/status`
- **AND** test verifies response status is 200 OK
- **AND** test verifies response JSON contains array of functions
- **AND** test verifies each regular function has `is_process: false`
- **AND** test verifies each regular function has `process_status: null`

#### Scenario: Status retrieval with long-running processes e2e test

- **WHEN** e2e test retrieves status with long-running processes deployed
- **THEN** test deploys one or more functions with `PROCESS=true` environment variable via `POST /api/deploy`
- **AND** test makes real HTTP GET request to `http://localhost:8081/api/status`
- **AND** test verifies response status is 200 OK
- **AND** test verifies response JSON contains array of functions
- **AND** test verifies each process function has `is_process: true`
- **AND** test verifies each process function has `process_status` object (not null)
- **AND** test verifies `process_status` includes `enabled` field (boolean)
- **AND** test verifies `process_status` includes `restart_count` field (integer)
- **AND** test verifies `process_status` includes `running` field (boolean)

#### Scenario: Mixed functions and processes e2e test

- **WHEN** e2e test retrieves status with both regular functions and processes deployed
- **THEN** test deploys both regular functions and long-running processes via `POST /api/deploy`
- **AND** test makes real HTTP GET request to `http://localhost:8081/api/status`
- **AND** test verifies response status is 200 OK
- **AND** test verifies response JSON contains all functions
- **AND** test verifies regular functions have `is_process: false` and `process_status: null`
- **AND** test verifies process functions have `is_process: true` and detailed `process_status` object

#### Scenario: Authentication required e2e test

- **WHEN** e2e test makes request without authentication
- **THEN** test makes real HTTP GET request to `http://localhost:8081/api/status` without `Authorization` header
- **AND** test verifies response status is 401 Unauthorized
- **AND** test verifies response JSON contains `{"error": "unauthorized"}`
