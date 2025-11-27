# Change: Add Database Query Layer Unit Tests

## Why

The database query layer (`internal/database/query.go`) contains critical CRUD operations that services depend on, but currently lacks unit tests. These operations handle function upserts, metadata retrieval, binary retrieval, and environment variable management. Unit tests are needed to ensure these operations work correctly, handle errors properly, and maintain data consistency through transactions.

## What Changes

- Add unit tests for `internal/database/query.go`:
  - Test `UpsertFunction()` - insert new function, update existing function, transaction handling, environment variable management, error cases
  - Test `GetFunctionMetadata()` - retrieve metadata by name, handle not found errors
  - Test `GetFunctionBinary()` - retrieve binary by ID, handle not found errors
  - Test `GetFunctionEnvVars()` - retrieve all environment variables, handle empty results
- Use pgxmock for mocking database operations (following patterns in `internal/database/schema_test.go`)
- Test transaction rollback behavior on errors
- Test concurrent access scenarios
- Follow existing testing patterns:
  - Test naming: `TestFunctionName_Scenario` (see `internal/database/database_test.go`, `internal/database/schema_test.go`)
  - Use `pgxmock.NewPool()` for creating mock database pools (see `internal/database/schema_test.go`)
  - Use `context.Background()` for database operations
  - Error checking with `errors.Is()` for wrapped errors (see `internal/database/database_test.go`)
  - Table-driven tests and subtests where appropriate (see `internal/config/config_test.go`)

## Impact

- Affected specs: `testing` (modified capability - adding new requirement)
- Affected code:
  - `internal/database/query_test.go` (new file)
- Testing approach: Unit tests only (using mocks, no real database connections)
