# Change: Add Missing E2E Tests for Funk Execution and Deletion

## Why

The system currently has e2e tests for the deploy endpoint, but is missing e2e tests for two critical endpoints:
1. Function execution endpoint (`POST /api/funk/<function-name>`) - validates complete execution flow including environment variable injection and payload handling
2. Function deletion endpoint (`DELETE /api/funk/<function-name>`) - validates complete deletion flow including database and filesystem cleanup

These e2e tests are essential for validating the complete system behavior end-to-end, ensuring that function execution correctly reads both environment variables and input payload, and that deletion properly cleans up all resources.

## What Changes

- Add e2e test for funk execution endpoint that validates:
  - Function execution with environment variables and input payload
  - Response JSON contains evidence that both env vars and payload were read
  - Binary caching behavior
  - JSON output validation
- Add e2e test for function deletion endpoint that validates:
  - Successful deletion of function from database
  - CASCADE deletion of environment variables
  - Filesystem cleanup of cached binaries and JSON files
  - Idempotent deletion behavior
- Create test function binary that reads both env vars and input payload and outputs JSON reflecting both

## Impact

- Affected specs: `testing`
- Affected code:
  - `e2e-tests/` - Add new test files for funk execution and deletion
  - Test function binary creation (for validating env vars and payload reading)
- No breaking changes to existing functionality

