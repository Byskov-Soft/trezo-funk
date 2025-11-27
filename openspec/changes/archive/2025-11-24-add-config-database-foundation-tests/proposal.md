# Change: Add Configuration and Database Foundation Unit Tests

## Why

The application currently lacks unit tests for core infrastructure components (configuration and database foundation). These components are critical to the application's operation and should be thoroughly tested to ensure reliability and catch regressions early. These tests will establish the testing foundation and patterns for subsequent test implementations.

## What Changes

- Add unit tests for `internal/config/config.go`:
  - Test `Load()` function with various environment variable scenarios
  - Test `Validate()` method for required field validation
  - Test helper functions (`getEnvOrDefault`, `getEnvAsIntOrDefault`, `getEnvAsDurationOrDefault`)
- Add unit tests for `internal/database/database.go`:
  - Test `New()` connection pool creation with retry logic (mocked)
  - Test `ConnectAndInitializeSchema()` error handling
  - Test `Ping()` and `Close()` methods (mocked)
- Add unit tests for `internal/database/schema.go`:
  - Test `InitializeSchema()` table and index creation (mocked)
  - Test idempotent behavior
- Establish testing patterns and utilities for future test batches
- Use standard Go testing package with table-driven tests
- Use mocks for database dependencies (pgxmock or similar)

## Impact

- Affected specs: `testing` (new capability)
- Affected code:
  - `internal/config/config_test.go` (new file)
  - `internal/database/database_test.go` (new file)
  - `internal/database/schema_test.go` (new file)
- Testing approach: Unit tests only (no integration test setup/teardown, no real database connections)
