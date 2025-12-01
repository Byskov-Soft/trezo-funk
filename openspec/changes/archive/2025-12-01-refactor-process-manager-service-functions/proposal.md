# Change: Refactor Process Manager Service - Break Up Large Functions

## Why

The process manager service has a large `StartProcess()` function (107 lines) that handles multiple concerns including validation, database checks, binary retrieval, environment setup, and process starting. Additionally, `StopProcess`, `DisableProcess`, and `EnableProcess` share common patterns that could be extracted into helper functions. This makes the code harder to understand, test, and maintain.

## What Changes

- Extract validation logic (checking if process exists, is running, is disabled) into separate helper functions
- Extract database retrieval operations (binary, env vars) into helper functions
- Extract environment variable preparation into a dedicated function
- Split the file into multiple files within the same package:
  - `processmanager.go` - main service and types
  - `process_start.go` - start process logic
  - `process_stop.go` - stop process logic
  - `process_enable_disable.go` - enable/disable logic
  - `process_helpers.go` - shared helper functions
- Keep all functions focused on single responsibilities (ideally <50 lines each)
- Maintain all existing behavior and test coverage

## Impact

- Affected specs: `golang-application` (Process Management Service requirement)
- Affected code: `internal/server/service/processmanager/processmanager.go`
- Test coverage: All existing behavior must be maintained; tests should be added if they don't exist

