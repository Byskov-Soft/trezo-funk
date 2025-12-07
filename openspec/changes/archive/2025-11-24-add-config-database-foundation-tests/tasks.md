## 1. Test Infrastructure Setup

- [x] 1.1 Add testing dependencies to go.mod (pgxmock or similar for database mocking)
- [x] 1.2 Create test helper utilities if needed (test fixtures, common assertions)

## 2. Configuration Tests

- [x] 2.1 Create `internal/config/config_test.go`
- [x] 2.2 Test `Load()` with all environment variables set
- [x] 2.3 Test `Load()` with missing environment variables (uses defaults)
- [x] 2.4 Test `Load()` with invalid integer values (uses defaults)
- [x] 2.5 Test `Load()` with invalid duration values (uses defaults)
- [x] 2.6 Test `Validate()` with all required fields present
- [x] 2.7 Test `Validate()` with missing FUNK_DB_USER
- [x] 2.8 Test `Validate()` with missing FUNK_DB_PASSWORD
- [x] 2.9 Test `Validate()` with missing FUNK_DB_NAME
- [x] 2.10 Test `getEnvOrDefault()` helper function
- [x] 2.11 Test `getEnvAsIntOrDefault()` helper function
- [x] 2.12 Test `getEnvAsDurationOrDefault()` helper function

## 3. Database Connection Tests

- [x] 3.1 Create `internal/database/database_test.go`
- [x] 3.2 Test `New()` with valid configuration (mocked pool)
- [x] 3.3 Test `New()` connection retry logic (mocked failures)
- [x] 3.4 Test `New()` returns error after max retries
- [x] 3.5 Test `New()` with invalid connection string
- [x] 3.6 Test `ConnectAndInitializeSchema()` success path (mocked)
- [x] 3.7 Test `ConnectAndInitializeSchema()` connection failure
- [x] 3.8 Test `ConnectAndInitializeSchema()` schema initialization failure
- [x] 3.9 Test `Ping()` with active connection (mocked)
- [x] 3.10 Test `Ping()` with failed connection (mocked)
- [x] 3.11 Test `Close()` properly closes connection pool (mocked)
- [x] 3.12 Test `Close()` handles nil pool gracefully

## 4. Database Schema Tests

- [x] 4.1 Create `internal/database/schema_test.go`
- [x] 4.2 Test `InitializeSchema()` creates function table (mocked)
- [x] 4.3 Test `InitializeSchema()` creates environment table (mocked)
- [x] 4.4 Test `InitializeSchema()` creates all indexes (mocked)
- [x] 4.5 Test `InitializeSchema()` is idempotent (can run multiple times)
- [x] 4.6 Test `InitializeSchema()` returns error on table creation failure
- [x] 4.7 Test `InitializeSchema()` returns error on index creation failure

## 5. Validation

- [x] 5.1 Run `go test ./internal/config` and verify all tests pass
- [x] 5.2 Run `go test ./internal/database` and verify all tests pass
- [x] 5.3 Run `go test -cover ./internal/config` and verify coverage
- [x] 5.4 Run `go test -cover ./internal/database` and verify coverage
- [x] 5.5 Verify no integration test dependencies (no real database setup/teardown)
- [x] 5.6 Verify tests use mocks for database dependencies
