# Change: Update E2E Tests for New Endpoints

## Why

The e2e-tests directory contains outdated tests that no longer match the current API implementation. The delete endpoint has changed from `DELETE /api/funk/{function-name}` to `DELETE /api/resource/{name}/delete`, and several new endpoints have been added that require e2e test coverage:

- Process management endpoints (`/api/process/{function-name}/start`, `/stop`, `/disable`, `/enable`)
- Status overview endpoint (`/api/status`)

Without updated e2e tests, we cannot verify that these endpoints work correctly in a real deployment environment.

## What Changes

- **BREAKING**: Update `delete_test.go` to use new endpoint `DELETE /api/resource/{name}/delete` instead of `DELETE /api/funk/{function-name}`
- Add e2e tests for `POST /api/process/{function-name}/start` endpoint
- Add e2e tests for `POST /api/process/{function-name}/stop` endpoint
- Add e2e tests for `POST /api/process/{function-name}/disable` endpoint
- Add e2e tests for `POST /api/process/{function-name}/enable` endpoint
- Add e2e tests for `GET /api/status` endpoint
- Update test scenarios to match current API behavior (e.g., resource deletion stops running processes)

## Impact

- Affected specs: `testing`
- Affected code:
  - `e2e-tests/delete_test.go` - Update to use new delete endpoint
  - `e2e-tests/` - Add new test files for process management and status endpoints
  - Test coverage will improve for new endpoints
