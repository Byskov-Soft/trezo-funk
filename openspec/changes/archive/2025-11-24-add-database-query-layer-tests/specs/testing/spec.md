## ADDED Requirements

### Requirement: Database Query Layer Unit Tests

The application SHALL have unit tests for database query operations using mocks.

#### Scenario: UpsertFunction insert tests

- **WHEN** UpsertFunction tests are run
- **THEN** `UpsertFunction()` is tested to insert new function successfully (mocked)
- **AND** `UpsertFunction()` is tested to return IsUpdate=false for new function
- **AND** `UpsertFunction()` is tested to handle empty environment variables map correctly

#### Scenario: UpsertFunction update tests

- **WHEN** UpsertFunction update tests are run
- **THEN** `UpsertFunction()` is tested to update existing function with same name (mocked)
- **AND** `UpsertFunction()` is tested to return IsUpdate=true for existing function
- **AND** `UpsertFunction()` is tested to replace all existing environment variables on update

#### Scenario: UpsertFunction environment variable tests

- **WHEN** UpsertFunction environment variable tests are run
- **THEN** `UpsertFunction()` is tested to insert environment variables correctly (mocked)
- **AND** `UpsertFunction()` is tested to delete old environment variables before inserting new ones on update
- **AND** `UpsertFunction()` is tested to handle multiple environment variables correctly

#### Scenario: UpsertFunction transaction tests

- **WHEN** UpsertFunction transaction tests are run
- **THEN** `UpsertFunction()` is tested to roll back transaction on any error (mocked)
- **AND** `UpsertFunction()` is tested to commit transaction on success (mocked)
- **AND** `UpsertFunction()` is tested to handle connection failures during transaction

#### Scenario: GetFunctionMetadata tests

- **WHEN** GetFunctionMetadata tests are run
- **THEN** `GetFunctionMetadata()` is tested to return correct metadata for existing function (mocked)
- **AND** `GetFunctionMetadata()` is tested to return error for non-existent function
- **AND** `GetFunctionMetadata()` is tested to return error on query failure (mocked)

#### Scenario: GetFunctionBinary tests

- **WHEN** GetFunctionBinary tests are run
- **THEN** `GetFunctionBinary()` is tested to retrieve binary data correctly (mocked)
- **AND** `GetFunctionBinary()` is tested to return error for non-existent function
- **AND** `GetFunctionBinary()` is tested to return error on query failure (mocked)

#### Scenario: GetFunctionEnvVars tests

- **WHEN** GetFunctionEnvVars tests are run
- **THEN** `GetFunctionEnvVars()` is tested to return all environment variables (mocked)
- **AND** `GetFunctionEnvVars()` is tested to return empty map when no env vars exist
- **AND** `GetFunctionEnvVars()` is tested to return error on query failure (mocked)

#### Scenario: Query layer test isolation

- **WHEN** query layer unit tests are examined
- **THEN** tests use pgxmock for mocking database operations
- **AND** tests do not require real database connections
- **AND** tests follow table-driven test patterns where appropriate
- **AND** tests use subtests for better organization

