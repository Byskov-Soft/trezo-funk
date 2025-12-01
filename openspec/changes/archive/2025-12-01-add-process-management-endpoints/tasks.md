## 1. Database Schema Changes

- [x] 1.1 Add `enabled` column to `function` table in `internal/database/schema.go`
  - Column type: BOOLEAN, nullable, no default (NULL means enabled)
  - Update schema initialization SQL

## 2. Database Query Layer

- [x] 2.1 Add `SetProcessEnabled` method to `internal/database/query-process.go`

  - Updates `enabled` column for a function
  - Takes functionID and boolean enabled value

- [x] 2.2 Add `GetProcessEnabled` method to `internal/database/query-process.go`

  - Retrieves enabled state (true, false, or NULL) for a function
  - Returns error if function not found

- [x] 2.3 Modify `GetAllProcessFunctions` in `internal/database/query-process.go`

  - Add WHERE clause: `WHERE f.pid IS NOT NULL AND (f.enabled IS NULL OR f.enabled = true)`
  - Include `enabled` column in SELECT and ProcessFunction struct
  - Update ProcessFunction struct to include Enabled field

- [x] 2.4 Update `ProcessManager` interface in `internal/database/interfaces.go`

  - Add `SetProcessEnabled(ctx context.Context, functionID int, enabled bool) error`
  - Add `GetProcessEnabled(ctx context.Context, functionID int) (*bool, error)`

- [x] 2.5 Add query method to get all functions for overview endpoint
  - Create `GetAllFunctions` method in `internal/database/query-process.go`
  - Returns all functions with process status information
  - Includes enabled, pid, restart_count for processes

## 3. Process Management Service

- [x] 3.1 Create `internal/server/service/processmanager/processmanager.go`

  - Service struct with database and process runner dependencies
  - Methods: StartProcess, StopProcess, DisableProcess, EnableProcess, GetProcessOverview

- [x] 3.2 Implement `StartProcess` method

  - Validates function exists and is a process
  - Checks process is not already running
  - Resets restart_count to 0
  - Calls ProcessRunner.StartProcess (bypasses MAX_PROCESS_TRY)
  - Returns structured result

- [x] 3.3 Implement `StopProcess` method

  - Retrieves function and PID
  - Calls ProcessRunner.StopProcess
  - Clears PID and resets restart_count
  - Returns structured result

- [x] 3.4 Implement `DisableProcess` method

  - Validates function is a process
  - Sets enabled to false in database
  - Returns structured result

- [x] 3.5 Implement `EnableProcess` method

  - Validates function is a process
  - Sets enabled to true in database
  - Returns structured result

- [x] 3.6 Implement `GetProcessOverview` method
  - Queries all functions from database
  - Determines which are processes
  - Checks process state (PID, enabled, restart_count, running)
  - Returns structured overview

## 4. Process Runner Updates

- [x] 4.1 Modify `ProcessRunner.StartProcess` in `internal/server/service/processrunner/processrunner.go`

  - Add parameter or context flag to indicate manual start
  - Reset restart_count to 0 before starting (for manual starts)
  - Document that manual starts bypass MAX_PROCESS_TRY
  - Note: restart_count reset is handled in ProcessManagementService before calling StartProcess

- [x] 4.2 Update `ProcessRunner.StopProcess` to reset restart_count
  - When stopping process, reset restart_count to 0 in database
  - Note: ClearProcessPID already resets restart_count, and StopProcess calls ClearProcessPID

## 5. Scheduler Updates

- [x] 5.1 Verify scheduler uses updated `GetAllProcessFunctions`
  - Scheduler already calls `GetAllProcessFunctions` which will now filter by enabled
  - No changes needed if query layer is updated correctly

## 6. API Handlers

- [x] 6.1 Create `internal/server/api/process_start.go`

  - Handler for `POST /api/process/{function-name}/start`
  - Validates authentication
  - Calls process management service
  - Returns appropriate HTTP responses

- [x] 6.2 Create `internal/server/api/process_stop.go`

  - Handler for `POST /api/process/{function-name}/stop`
  - Validates authentication
  - Calls process management service
  - Returns appropriate HTTP responses

- [x] 6.3 Create `internal/server/api/process_disable.go`

  - Handler for `POST /api/process/{function-name}/disable`
  - Validates authentication
  - Calls process management service
  - Returns appropriate HTTP responses

- [x] 6.4 Create `internal/server/api/process_enable.go`

  - Handler for `POST /api/process/{function-name}/enable`
  - Validates authentication
  - Calls process management service
  - Returns appropriate HTTP responses

- [x] 6.5 Create `internal/server/api/status.go`
  - Handler for `GET /api/status`
  - Validates authentication
  - Calls process management service
  - Returns JSON overview of all functions and processes

## 7. Router Registration

- [x] 7.1 Update `internal/server/router.go`
  - Register new process management endpoints
  - Apply authentication middleware
  - Wire up process management service dependencies

## 8. Server Dependencies

- [x] 8.1 Update `internal/server/server.go`
  - Add process management service to Server struct
  - Initialize service with database and process runner
  - Pass service to router registration

## 9. Testing

- [ ] 9.1 Add unit tests for database query methods

  - Test `SetProcessEnabled`
  - Test `GetProcessEnabled`
  - Test modified `GetAllProcessFunctions` filtering
  - Test `GetAllFunctions` for overview

- [ ] 9.2 Add unit tests for process management service

  - Test `StartProcess` (success, already running, not found, non-process)
  - Test `StopProcess` (success, not running, not found)
  - Test `DisableProcess` (success, not found, non-process)
  - Test `EnableProcess` (success, not found, non-process)
  - Test `GetProcessOverview` (empty, mixed functions/processes)

- [ ] 9.3 Add integration tests for API handlers

  - Test `POST /api/process/{name}/start` (all scenarios)
  - Test `POST /api/process/{name}/stop` (all scenarios)
  - Test `POST /api/process/{name}/disable` (all scenarios)
  - Test `POST /api/process/{name}/enable` (all scenarios)
  - Test `GET /api/status` (all scenarios)
  - Test authentication requirements

- [ ] 9.4 Add e2e tests for process management
  - Deploy a process, start it, stop it, disable it, enable it
  - Verify scheduler respects enabled flag
  - Verify overview endpoint shows correct status
