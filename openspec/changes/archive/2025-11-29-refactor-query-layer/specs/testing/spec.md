# testing Spec Delta

## MODIFIED Requirements

### Requirement: Database Query Layer Unit Tests

The application SHALL have tests for database query operations. Database package tests use real database connections, while other tests use mocks.

#### Scenario: UpsertFunction insert tests

- **WHEN** UpsertFunction tests are run
- **THEN** `UpsertFunction()` is tested to insert new function successfully
- **AND** `UpsertFunction()` is tested to return IsUpdate=false for new function
- **AND** `UpsertFunction()` is tested to handle empty environment variables map correctly
- **AND** tests exercise actual `DB.UpsertFunction()` method (with real database for database package tests, with mock pool for other tests)
- **AND** tests are located in `internal/database/query/query_test.go`

#### Scenario: UpsertFunction update tests

- **WHEN** UpsertFunction update tests are run
- **THEN** `UpsertFunction()` is tested to update existing function with same name
- **AND** `UpsertFunction()` is tested to return IsUpdate=true for existing function
- **AND** `UpsertFunction()` is tested to replace all existing environment variables on update
- **AND** tests exercise actual `DB.UpsertFunction()` method (with real database for database package tests, with mock pool for other tests)
- **AND** tests are located in `internal/database/query/query_test.go`

#### Scenario: UpsertFunction transaction tests

- **WHEN** UpsertFunction transaction tests are run
- **THEN** `UpsertFunction()` is tested to handle empty environment variables correctly
- **AND** `UpsertFunction()` is tested to verify transaction atomicity (function + environment variables)
- **AND** tests verify all operations succeed or all fail together
- **AND** tests are located in `internal/database/query/query_test.go`

#### Scenario: GetFunctionMetadata tests

- **WHEN** GetFunctionMetadata tests are run
- **THEN** `GetFunctionMetadata()` is tested to retrieve metadata for existing function
- **AND** `GetFunctionMetadata()` is tested to return error for non-existent function
- **AND** tests verify ID and UpdatedAt fields are returned correctly
- **AND** tests are located in `internal/database/query/query_test.go`

#### Scenario: GetFunctionBinary tests

- **WHEN** GetFunctionBinary tests are run
- **THEN** `GetFunctionBinary()` is tested to retrieve binary for existing function
- **AND** `GetFunctionBinary()` is tested to return error for non-existent function
- **AND** tests verify binary data is returned correctly
- **AND** tests are located in `internal/database/query/query_test.go`

#### Scenario: GetFunctionEnvVars tests

- **WHEN** GetFunctionEnvVars tests are run
- **THEN** `GetFunctionEnvVars()` is tested to retrieve multiple environment variables
- **AND** `GetFunctionEnvVars()` is tested to return empty map when no variables exist
- **AND** tests verify all key-value pairs are returned correctly
- **AND** tests are located in `internal/database/query/query_test.go`

#### Scenario: DeleteFunction tests

- **WHEN** DeleteFunction tests are run
- **THEN** `DeleteFunction()` is tested to delete existing function and return its ID
- **AND** `DeleteFunction()` is tested to return 0 for non-existent function (idempotent)
- **AND** `DeleteFunction()` is tested to verify CASCADE deletion of environment variables
- **AND** `DeleteFunction()` is tested to verify only specified function is deleted when multiple exist
- **AND** tests are located in `internal/database/query/query_test.go`

#### Scenario: Database integration tests

- **WHEN** database integration tests are run
- **THEN** tests verify foreign key CASCADE delete behavior
- **AND** tests verify data consistency across function and environment tables
- **AND** tests use real database connections via test-integration.sh
- **AND** tests are located in `internal/database/query/query_test.go`

## ADDED Requirements

### Requirement: Query Package Test Organization

The application SHALL organize database query tests in the query package with clear documentation of test dependencies.

#### Scenario: Query test file location

- **WHEN** query test files are examined
- **THEN** query integration tests are located in `internal/database/query/query_test.go`
- **AND** tests use package `query` declaration
- **AND** tests import parent `database` package for DB type and test helpers
- **AND** tests follow same patterns as original query_test.go

#### Scenario: Query test imports

- **WHEN** query test imports are examined
- **THEN** tests import `trezo-funk/internal/database` for DB type and connection setup
- **AND** tests import standard library packages (context, testing, time)
- **AND** tests use `setupTestDB()` helper from database package or define locally
- **AND** tests maintain same mocking strategy documentation as before refactoring

