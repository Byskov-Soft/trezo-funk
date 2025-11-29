# Change: Unify Test Infrastructure

## Why

The current test infrastructure separates unit tests and integration tests, creating unnecessary complexity. Database unit tests (`database_test.go`) provide minimal value as they primarily test third-party library behavior (`pgxpool.ParseConfig`) and isolated logic without exercising actual functions. Integration tests already provide comprehensive coverage of real database behavior. Additionally, the separation between unit and integration tests creates confusion about which tests to run and when.

## What Changes

- **BREAKING**: Remove database unit tests (`database_test.go`, `query_test.go`, `schema_test.go`) - integration tests already cover all meaningful scenarios
- **BREAKING**: Remove `_integration` suffix from integration test files (e.g., `database_integration_test.go` → `database_test.go`, `query_integration_test.go` → `query_test.go`, `schema_integration_test.go` → `schema_test.go`)
- Add documentation comments at the top of test files explaining what is mocked and what is real
- Unify test infrastructure: all tests run via `test-integration.sh` (real database required)
- Update `Taskfile.yml` to have single `test` task (remove `test:integration` task)
- Update test file comments to document mocking strategy:
  - HTTP requests: Real (using `httptest` for isolated HTTP testing, not mocked)
  - Database: Mocked (using `pgxmock`) except for database package tests themselves which use real database
  - File operations: Real (actual file system operations)

## Impact

- Affected specs: `testing`
- Affected code:
  - `internal/database/database_test.go` (removed - unit tests)
  - `internal/database/query_test.go` (removed - unit tests)
  - `internal/database/schema_test.go` (removed - unit tests)
  - `internal/database/database_integration_test.go` → `internal/database/database_test.go` (renamed)
  - `internal/database/query_integration_test.go` → `internal/database/query_test.go` (renamed)
  - `internal/database/schema_integration_test.go` → `internal/database/schema_test.go` (renamed)
  - `Taskfile.yml` (updated)
  - All test files (add mocking documentation comments)
- Breaking changes: Test execution now always requires database via `test-integration.sh`
