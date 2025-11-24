# Change: Refactor Funk Execution Handler

## Why

The `Funk` handler in `internal/server/handlers/funk.go` is currently too long and handles too many responsibilities, mixing HTTP request/response concerns with function execution logic, binary caching, and file I/O operations. This makes the code difficult to test, maintain, and extend. Additionally, the current implementation does not validate function output format, which could lead to inconsistent API responses. We need to separate concerns by extracting a dedicated function runner that handles execution details, and add validation to ensure function binaries only output valid JSON.

## What Changes

- Refactor `Funk` handler to focus primarily on HTTP request parsing, validation, and response writing
- Extract function execution logic into a new `FunctionRunner` component that handles:
  - Binary caching and retrieval
  - Environment variable setup
  - Process execution
  - Output validation (must be valid JSON)
- Add JSON validation for function output - function binaries MUST output valid JSON or execution fails
- Update response handling to return JSON with appropriate Content-Type when validation passes
- Maintain existing behavior for error handling and cleanup

## Impact

- Affected specs: `http-api` (modified endpoint behavior - now validates JSON output), `golang-application` (new internal component structure)
- Affected code:
  - `internal/server/handlers/funk.go` (refactored to delegate to runner)
  - New file: `internal/server/runner/runner.go` (or similar location for function runner)
  - Response format changes from `text/plain` to `application/json` for successful executions
