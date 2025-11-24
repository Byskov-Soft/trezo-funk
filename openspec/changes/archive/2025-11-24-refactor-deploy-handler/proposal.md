# Change: Refactor Deploy Handler

## Why

The `Deploy` handler in `internal/server/handlers/deploy.go` is currently too long and handles too many responsibilities, mixing HTTP request/response concerns with multipart form parsing, validation, and database operations. This makes the code difficult to test, maintain, and extend. The handler currently spans 203 lines and combines concerns like request parsing, validation, database upserts, and response formatting. We need to separate concerns by extracting a dedicated deployment service that handles deployment logic, while keeping the handler focused on HTTP-specific concerns.

## What Changes

- Refactor `Deploy` handler to focus primarily on HTTP request parsing, response writing, and error handling
- Extract deployment logic into a new `DeploymentService` component that handles:
  - Multipart form parsing and validation
  - Request validation using validator library
  - Database upsert operations
  - Response formatting
- Maintain existing behavior for error handling and response formats
- Keep all existing validation rules and business logic intact
- Preserve the upsert behavior (new functions get 201, updates get 200)

## Impact

- Affected specs: `http-api` (modified internal structure, same external behavior), `golang-application` (new internal component structure)
- Affected code:
  - `internal/server/handlers/deploy.go` (refactored to delegate to deployment service)
  - New file: `internal/server/deployer/deployer.go` (or similar location for deployment service)
- No changes to external API behavior or response formats
- Improved testability and maintainability of deployment logic
