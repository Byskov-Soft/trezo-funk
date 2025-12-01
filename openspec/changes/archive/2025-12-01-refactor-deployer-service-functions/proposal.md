# Change: Refactor Deployer Service - Break Up Large Functions

## Why

The deployer service has large functions that handle multiple concerns, making the code harder to understand, test, and maintain. The `Deploy()` function (101 lines) handles process checking, stopping existing processes, database operations, and process starting. The `parseRequest()` function (66 lines) handles multipart form parsing, validation, and environment variable extraction. These functions should be split into smaller, more focused functions with clear responsibilities.

## What Changes

- Extract process management logic (checking, stopping, starting) into separate helper functions
- Extract request parsing into smaller functions (form parsing, file extraction, env var parsing)
- Extract validation logic into focused functions
- Split the long-running process detection and handling into separate functions
- Refactor `Deploy()` to orchestrate smaller, focused functions
- Refactor `parseRequest()` to use extracted helper functions
- Keep all functions focused on single responsibilities (ideally <50 lines each)
- Maintain all existing behavior, error handling, and test coverage

## Impact

- Affected specs: `golang-application` (Deployment Service Component requirement)
- Affected code: `internal/server/service/deployer/deployer.go`
- Test coverage: All existing tests in `internal/server/service/deployer/deployer_test.go` must continue to pass

