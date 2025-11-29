# Change: Add Function Deletion Endpoint

## Why

Users need the ability to remove deployed functions from the system when they are no longer needed. Currently, there is no way to delete functions once they are deployed via `/api/deploy`. This creates technical debt as unused functions accumulate in the database and filesystem.

## What Changes

- Add `DELETE /api/funk/<function-name>` endpoint for removing functions
- Delete function record and associated environment variables from database (CASCADE)
- Clean up all cached binary and JSON payload files from `/tmp/trezo-funk/` directory
- Return 200 OK with no body for both successful deletion and already-deleted functions (idempotent)
- Implement deletion service layer following existing architecture patterns
- Add comprehensive tests for deletion endpoint and service

## Impact

- Affected specs: `http-api`, `database-schema`, `golang-application`, `testing`
- Affected code:
  - `internal/database/query.go` - Add `DeleteFunction()` method
  - `internal/server/api/` - Add DELETE handler and tests
  - `internal/server/service/` - Add deletion service (or extend existing service)
  - `internal/server/router.go` - Register DELETE route
- Test files:
  - `internal/server/api/delete_test.go` - Handler tests with real filesystem (following funk_test.go pattern)
  - `internal/server/service/deleter/deleter_test.go` - Service tests
  - `internal/database/query_test.go` - Database tests (unit and integration)
- No breaking changes to existing functionality

