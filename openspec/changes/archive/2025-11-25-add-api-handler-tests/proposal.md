# Change: Add API Handler Tests

## Why

API handlers need comprehensive unit tests to ensure correct HTTP status codes, response formats, error handling, and integration with service layers. These tests validate the HTTP request/response layer independently from business logic, following the testing strategy outlined in Batch 5.

## What Changes

- Add unit tests for `internal/server/api/health.go` handler
- Add unit tests for `internal/server/api/test.go` handler
- Add unit tests for `internal/server/api/deploy.go` handler
- Add unit tests for `internal/server/api/funk.go` handler
- Tests use `httptest` package for HTTP testing
- Tests mock service layer dependencies using interfaces
- Tests validate HTTP status codes, response formats, Content-Type headers, and error responses
- Tests validate context timeout handling

## Impact

- Affected specs: `testing` (new requirement for API handler unit tests)
- Affected code:
  - `internal/server/api/health_test.go` (new test file)
  - `internal/server/api/test_test.go` (new test file)
  - `internal/server/api/deploy_test.go` (new test file)
  - `internal/server/api/funk_test.go` (new test file)
