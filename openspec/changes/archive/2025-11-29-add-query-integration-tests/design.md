# Design: Integration Tests for Database Query Operations

## Overview

Integration tests for `internal/database/query.go` will validate query operations against a real PostgreSQL database, testing transaction behavior, data persistence, and error handling that cannot be fully validated with mocks.

## Test Scope

### Methods to Test

1. **UpsertFunction()**

   - Insert new function with environment variables
   - Update existing function (replace binary, description, env vars)
   - Transaction rollback on error
   - Empty environment variables handling
   - Foreign key constraint validation

2. **GetFunctionMetadata()**

   - Retrieve metadata for existing function
   - Error handling for non-existent function

3. **GetFunctionBinary()**

   - Retrieve binary data for existing function
   - Error handling for non-existent function

4. **GetFunctionEnvVars()**
   - Retrieve multiple environment variables
   - Empty result handling
   - Error handling

## Test Data Isolation

Tests will use database transactions for isolation:

- Each test begins a transaction
- Test operations execute within transaction
- Transaction is rolled back at test completion
- This ensures tests don't interfere with each other

## Test Structure

Tests will follow the existing integration test pattern:

- Use `//go:build integration` build tag
- File name: `query_integration_test.go`
- Use `getTestConfig(t)` helper from `database_integration_test.go`
- Initialize schema before each test (or use shared setup)
- Use transactions for data isolation

## Validation Points

1. **Transaction Atomicity**: Verify all-or-nothing behavior
2. **Data Persistence**: Verify data is correctly stored and retrieved
3. **Foreign Key Constraints**: Verify CASCADE delete behavior
4. **Error Handling**: Verify proper error messages and error types
5. **Data Consistency**: Verify related data (function + environment) stays consistent

## Trade-offs

- **Transaction-based isolation**: Fast and clean, but doesn't test commit behavior
- **Alternative**: Explicit cleanup (DELETE statements) - slower but tests full commit cycle
- **Decision**: Use transactions for speed and isolation; add explicit commit tests for critical paths

## Open Questions

None - the design follows established patterns from existing integration tests.
