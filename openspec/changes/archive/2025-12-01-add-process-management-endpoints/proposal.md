# Change: Add Process Management Endpoints

## Why

Users need the ability to manage long-running processes after deployment. Currently, processes can only be started during deployment and stopped during re-deployment. There's no way to:

- Manually start a stopped process
- Stop a running process without re-deploying
- Disable a process so the scheduler ignores it (useful for maintenance or debugging)
- Enable a disabled process
- Get an overview of all deployed functions and their process status

This change adds API endpoints for process lifecycle management and a status overview endpoint.

## What Changes

- Add `enabled` column to `function` table (nullable BOOLEAN, defaults to true for backward compatibility)
- Add `POST /api/process/{function-name}/start` endpoint to manually start a process (bypasses MAX_PROCESS_TRY limit, only attempts once)
- Add `POST /api/process/{function-name}/stop` endpoint to stop a running process
- Add `POST /api/process/{function-name}/disable` endpoint to disable a process (scheduler will ignore it)
- Add `POST /api/process/{function-name}/enable` endpoint to enable a disabled process
- Add `GET /api/status` endpoint to get overview of all deployed functions and their process status
- Modify scheduler to only monitor processes where `enabled` is true or NULL
- Process management endpoints require authentication (same as other API endpoints)

## Impact

- Affected specs: `http-api`, `database-schema`, `golang-application`
- Affected code:
  - `internal/database/schema.go` - Add `enabled` column
  - `internal/database/query-process.go` - Add queries for enabled/disabled state
  - `internal/server/api/` - New process management handlers
  - `internal/server/router.go` - Register new routes
  - `internal/server/service/scheduler/scheduler.go` - Filter by enabled flag
  - `internal/server/service/processrunner/processrunner.go` - Support manual start (bypass restart limit) without retries
