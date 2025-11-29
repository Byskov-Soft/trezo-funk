# Change: Add Integration Tests for Database Query Operations

## Why

The database query layer (`internal/database/query.go`) contains critical business logic for function management (upsert, retrieval) but currently only has unit tests with mocks. Integration tests against a real PostgreSQL database are needed to validate:

- Transaction atomicity and rollback behavior
- Data persistence and retrieval correctness
- Foreign key constraints and referential integrity
- Real database error handling
- End-to-end query execution with actual SQL

This extends the existing integration test infrastructure to cover query operations, complementing the connection and schema tests already in place.

## What Changes

- Add integration tests for `UpsertFunction()` method (insert, update, transaction rollback)
- Add integration tests for `GetFunctionMetadata()` method (existing, non-existent functions)
- Add integration tests for `GetFunctionBinary()` method (retrieval, error handling)
- Add integration tests for `GetFunctionEnvVars()` method (with variables, empty, error cases)
- Validate transaction isolation and data consistency
- Test foreign key relationships between function and environment tables

## Impact

- Affected specs: `testing/spec.md`
- Affected code: `internal/database/query_integration_test.go` (new file)
