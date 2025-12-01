# Change: Add Resource Delete Endpoint

## Why

Users need a unified endpoint to delete both regular functions and long-running processes. When deleting a process that is currently running, the system should gracefully stop the process before deletion to prevent orphaned processes. The existing `/api/funk/{function-name}` DELETE endpoint does not handle stopping running processes, which can leave processes running after their function definition is deleted.

## What Changes

- Add `DELETE /api/resource/<name>/delete` endpoint for removing functions and processes
- If deleting a process that is running, stop it first (SIGTERM, then SIGKILL if needed)
- Delete function record and associated environment variables from database (CASCADE)
- Clean up all cached binary and JSON payload files from `/tmp/trezo-funk/` directory
- Return 200 OK with no body for both successful deletion and already-deleted resources (idempotent)
- Extend deletion service to integrate with process management for stopping running processes
- Add comprehensive tests for the new endpoint

## Impact

- Affected specs: `http-api`, `golang-application`, `testing`
- Affected code:
  - `internal/server/api/` - Add new ResourceDelete handler
  - `internal/server/service/deleter/` - Extend deletion service to stop processes
  - `internal/server/router.go` - Register DELETE route for `/api/resource/{name}/delete`
- Test files:
  - `internal/server/api/resource_delete_test.go` - Handler tests with process stopping scenarios
  - `internal/server/service/deleter/deleter_test.go` - Extended service tests
- No breaking changes to existing functionality (existing `/api/funk/{function-name}` DELETE endpoint remains unchanged)

