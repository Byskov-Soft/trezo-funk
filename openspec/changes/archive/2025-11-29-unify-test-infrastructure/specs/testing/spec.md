## REMOVED Requirements

### Requirement: Database Connection Unit Tests

**Reason**: Database unit tests (`database_test.go`) provide minimal value as they primarily test third-party library behavior (`pgxpool.ParseConfig`) and isolated logic without exercising actual functions. Integration tests already provide comprehensive coverage of real database behavior including connection management, retry logic, and error handling.

**Migration**: Database connection testing is now handled entirely by integration tests in `internal/database/database_test.go` which use real PostgreSQL connections.

### Requirement: Database Schema Unit Tests

**Reason**: Database schema unit tests (`schema_test.go`) provide minimal value as they test mocked behavior rather than real database schema operations. Integration tests provide comprehensive coverage of real schema initialization behavior.

**Migration**: Database schema testing is now handled entirely by integration tests in `internal/database/schema_test.go` which use real PostgreSQL connections.

## MODIFIED Requirements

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

#### Scenario: UpsertFunction update tests

- **WHEN** UpsertFunction update tests are run
- **THEN** `UpsertFunction()` is tested to update existing function with same name
- **AND** `UpsertFunction()` is tested to return IsUpdate=true for existing function
- **AND** `UpsertFunction()` is tested to replace all existing environment variables on update
- **AND** tests exercise actual `DB.UpsertFunction()` method (with real database for database package tests, with mock pool for other tests)

#### Scenario: UpsertFunction environment variable tests

- **WHEN** UpsertFunction environment variable tests are run
- **THEN** `UpsertFunction()` is tested to insert environment variables correctly
- **AND** `UpsertFunction()` is tested to delete old environment variables before inserting new ones on update
- **AND** `UpsertFunction()` is tested to handle multiple environment variables correctly
- **AND** tests exercise actual `DB.UpsertFunction()` method (with real database for database package tests, with mock pool for other tests)

#### Scenario: UpsertFunction transaction tests

- **WHEN** UpsertFunction transaction tests are run
- **THEN** `UpsertFunction()` is tested to roll back transaction on any error
- **AND** `UpsertFunction()` is tested to commit transaction on success
- **AND** `UpsertFunction()` is tested to handle connection failures during transaction
- **AND** tests exercise actual `DB.UpsertFunction()` method to validate transaction logic (with real database for database package tests, with mock pool for other tests)

#### Scenario: GetFunctionMetadata tests

- **WHEN** GetFunctionMetadata tests are run
- **THEN** `GetFunctionMetadata()` is tested to return correct metadata for existing function
- **AND** `GetFunctionMetadata()` is tested to return error for non-existent function
- **AND** `GetFunctionMetadata()` is tested to return error on query failure
- **AND** tests exercise actual `DB.GetFunctionMetadata()` method (with real database for database package tests, with mock pool for other tests)

#### Scenario: GetFunctionBinary tests

- **WHEN** GetFunctionBinary tests are run
- **THEN** `GetFunctionBinary()` is tested to retrieve binary data correctly
- **AND** `GetFunctionBinary()` is tested to return error for non-existent function
- **AND** `GetFunctionBinary()` is tested to return error on query failure
- **AND** tests exercise actual `DB.GetFunctionBinary()` method (with real database for database package tests, with mock pool for other tests)

#### Scenario: GetFunctionEnvVars tests

- **WHEN** GetFunctionEnvVars tests are run
- **THEN** `GetFunctionEnvVars()` is tested to return all environment variables
- **AND** `GetFunctionEnvVars()` is tested to return empty map when no env vars exist
- **AND** `GetFunctionEnvVars()` is tested to return error on query failure
- **AND** tests exercise actual `DB.GetFunctionEnvVars()` method (with real database for database package tests, with mock pool for other tests)

#### Scenario: Query layer test isolation

- **WHEN** query layer tests are examined
- **THEN** database package tests (`internal/database/query_test.go`) use real database connections
- **AND** other tests use pgxmock for mocking database operations
- **AND** tests follow table-driven test patterns where appropriate
- **AND** tests use subtests for better organization
- **AND** tests can exercise actual `DB` methods through `DBPool` interface with mocks (for non-database package tests)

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

## ADDED Requirements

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
