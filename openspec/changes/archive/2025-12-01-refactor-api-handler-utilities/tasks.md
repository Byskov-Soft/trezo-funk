## 1. Implementation

- [x] 1.1 Create `internal/server/api/response.go` with JSON response utilities

  - [x] Add `RespondJSON(w, statusCode, data)` function for standardized JSON responses
  - [x] Add `RespondSuccess(w, statusCode, data)` convenience function
  - [x] Ensure Content-Type header is set correctly
  - [x] Write unit tests for response utilities

- [x] 1.2 Create `internal/server/api/errors.go` with centralized error handling

  - [x] Add `HandleDeploymentError(w, err)` function mapping deployer errors to HTTP status codes
  - [x] Add `HandleDeletionError(w, err)` function mapping deleter errors to HTTP status codes
  - [x] Add `HandleProcessManagementError(w, err)` function mapping processmanager errors to HTTP status codes
  - [x] Add generic `HandleServiceError(w, err)` helper if patterns emerge
  - [x] Ensure all error responses use consistent format via `utils.RespondError`
  - [x] Write unit tests for error handling utilities

- [x] 1.3 Refactor `deploy.go` to use shared utilities

  - [x] Replace `handleDeploymentError` with `errors.HandleDeploymentError`
  - [x] Replace manual JSON encoding with `response.RespondJSON`
  - [x] Update tests to verify behavior unchanged

- [x] 1.4 Refactor `resource_delete.go` to use shared utilities

  - [x] Replace `handleDeletionError` with `errors.HandleDeletionError`
  - [x] Update tests to verify behavior unchanged

- [x] 1.5 Refactor `process_start.go` to use shared utilities

  - [x] Replace `handleProcessManagementError` with `errors.HandleProcessManagementError`
  - [x] Replace manual JSON encoding with `response.RespondJSON`
  - [x] Update tests to verify behavior unchanged

- [x] 1.6 Refactor `process_stop.go` to use shared utilities

  - [x] Replace manual JSON encoding with `response.RespondJSON`
  - [x] Update tests to verify behavior unchanged

- [x] 1.7 Refactor `process_enable.go` to use shared utilities

  - [x] Replace `handleProcessManagementError` call with `errors.HandleProcessManagementError`
  - [x] Replace manual JSON encoding with `response.RespondJSON`
  - [x] Update tests to verify behavior unchanged

- [x] 1.8 Refactor `process_disable.go` to use shared utilities

  - [x] Replace `handleProcessManagementError` call with `errors.HandleProcessManagementError`
  - [x] Replace manual JSON encoding with `response.RespondJSON`
  - [x] Update tests to verify behavior unchanged

- [x] 1.9 Refactor `status.go` to use shared utilities

  - [x] Replace `handleProcessManagementError` call with `errors.HandleProcessManagementError`
  - [x] Replace manual JSON encoding with `response.RespondJSON`
  - [x] Update tests to verify behavior unchanged

- [x] 1.10 Refactor `funk.go` to use shared utilities (if applicable)

  - [x] Replace manual JSON encoding with `response.RespondJSON` where appropriate
  - [x] Update tests to verify behavior unchanged

- [x] 1.11 Remove duplicate error handler functions from individual handler files

  - [x] Remove `handleDeploymentError` from `deploy.go`
  - [x] Remove `handleDeletionError` from `resource_delete.go`
  - [x] Remove `handleProcessManagementError` from `process_start.go`

- [x] 1.12 Run full test suite to ensure all existing behavior is preserved
  - [x] Run `./bin/test.sh` to verify component tests pass
  - [ ] Run `./bin/test-e2e.sh` to verify end-to-end tests pass
  - [x] Verify all API endpoints return identical responses to before refactoring
