# Change: Refactor API Handler Utilities

## Why

API handlers in `internal/server/api/` have repeated patterns for error handling, response formatting, and request validation. This duplication makes it harder to maintain consistency, update error handling globally, and test shared utilities. Extracting common patterns into shared utilities will reduce code duplication and improve maintainability.

## What Changes

- Create `internal/server/api/response.go` for common JSON response utilities
- Create `internal/server/api/errors.go` for centralized error handling helpers that map service errors to HTTP responses
- Extract request validation utilities where appropriate
- Standardize error response formats across all handlers
- Refactor existing handlers to use the new shared utilities
- Maintain all existing API behavior and response formats

## Impact

- Affected specs: `golang-application` (code organization requirements)
- Affected code:
  - `internal/server/api/deploy.go` - use shared error handler
  - `internal/server/api/funk.go` - use shared response utilities
  - `internal/server/api/resource_delete.go` - use shared error handler
  - `internal/server/api/process_start.go` - use shared error handler and response utilities
  - `internal/server/api/process_stop.go` - use shared response utilities
  - `internal/server/api/process_enable.go` - use shared error handler and response utilities
  - `internal/server/api/process_disable.go` - use shared error handler and response utilities
  - `internal/server/api/status.go` - use shared error handler and response utilities
  - New files: `internal/server/api/response.go`, `internal/server/api/errors.go`
