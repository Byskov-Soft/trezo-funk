# Implementation Tasks

## 1. Database Schema

- [x] 1.1 Add `pid` column (INTEGER, nullable) to `function` table in `schema.go`
- [x] 1.2 Add `restart_count` column (INTEGER, default 0) to `function` table in `schema.go`
- [x] 1.3 Add database interface methods for PID and restart_count operations
- [x] 1.4 Implement `UpdateProcessPID(ctx, functionID, pid)` method
- [x] 1.5 Implement `GetProcessPID(ctx, functionID)` method
- [x] 1.6 Implement `IncrementRestartCount(ctx, functionID)` method
- [x] 1.7 Implement `GetAllProcessFunctions(ctx)` method (returns functions with non-null PID)
- [ ] 1.8 Add unit tests for PID and restart_count operations
- [ ] 1.9 Add integration tests with real database

## 2. Configuration

- [x] 2.1 Add `MAX_PROCESS_TRY` environment variable to server config
- [x] 2.2 Add default value (10) if not set
- [x] 2.3 Add validation for integer value
- [x] 2.4 Update `.env-example` with MAX_PROCESS_TRY documentation

## 3. Process Runner Service

- [x] 3.1 Create `internal/server/service/processrunner/` directory
- [x] 3.2 Create `ProcessRunner` struct with database dependency
- [x] 3.3 Implement `StartProcess(ctx, functionID, binaryData, envVars)` method
- [x] 3.4 Perform full binary validation using `binary.CheckBinary()` before starting
- [x] 3.5 Write binary to filesystem (similar to FunctionRunner)
- [x] 3.6 Spawn process using `exec.Command` with detached execution
- [x] 3.7 Capture PID from `cmd.Process.Pid`
- [x] 3.8 Store PID in database using `UpdateProcessPID()`
- [x] 3.9 Implement `StopProcess(ctx, functionID, pid)` method
- [x] 3.10 Send SIGTERM, wait for graceful shutdown (5 second timeout)
- [x] 3.11 Send SIGKILL if process still running after timeout
- [x] 3.12 Clear PID in database after stopping
- [ ] 3.13 Add unit tests with mocked database and process operations
- [ ] 3.14 Add integration tests with real process spawning

## 4. Deployment Service Integration

- [x] 4.1 Modify `parseRequest()` to detect `PROCESS=true` in environment variables
- [x] 4.2 Add `IsLongRunningProcess()` helper method
- [x] 4.3 Modify `Deploy()` to check for long-running process flag
- [x] 4.4 If PROCESS=true and function exists, call ProcessRunner.StopProcess() for existing PID
- [x] 4.5 After successful database upsert, if PROCESS=true, call ProcessRunner.StartProcess()
- [x] 4.6 Handle errors from process start (return deployment error)
- [ ] 4.7 Add unit tests for PROCESS=true detection
- [ ] 4.8 Add integration tests for deployment with PROCESS=true

## 5. Scheduler Service

- [x] 5.1 Create `internal/server/service/scheduler/` directory
- [x] 5.2 Create `ProcessScheduler` struct with database, process runner, and config dependencies
- [x] 5.3 Implement `CheckProcesses(ctx)` method to query all processes
- [x] 5.4 For each process, check if PID exists using `syscall.Kill(pid, 0)`
- [x] 5.5 If process is dead, read MAX_PROCESS_TRY from server configuration (default to 10 if not set)
- [x] 5.6 Check restart_count against MAX_PROCESS_TRY value
- [x] 5.7 If restart_count < MAX_PROCESS_TRY, restart process and increment count
- [x] 5.8 If restart_count >= MAX_PROCESS_TRY, log error and skip restart
- [x] 5.9 Implement `Start(ctx context.Context)` method to run scheduler in background goroutine
- [x] 5.10 Use ticker with configurable interval (default 30 seconds)
- [x] 5.11 Use context cancellation for graceful shutdown (check ctx.Done() in loop)
- [x] 5.12 Optionally use sync.Once or bool flag to prevent accidental double-start (defensive programming)
- [ ] 5.13 Add unit tests with mocked database and process checks
- [ ] 5.14 Add integration tests with real process monitoring

## 6. Server Integration

- [x] 6.1 Initialize ProcessRunner in `cmd/server/main.go`
- [x] 6.2 Initialize ProcessScheduler in `cmd/server/main.go`
- [x] 6.3 Start scheduler on server startup
- [x] 6.4 Stop scheduler on server shutdown
- [x] 6.5 Pass ProcessRunner to DeploymentService
- [x] 6.6 Update dependency injection for new services

## 7. Testing

- [ ] 7.1 Add end-to-end test: deploy long-running process, verify it starts
- [ ] 7.2 Add end-to-end test: re-deploy process, verify old stops and new starts
- [ ] 7.3 Add end-to-end test: kill process, verify scheduler restarts it
- [ ] 7.4 Add end-to-end test: exceed MAX_PROCESS_TRY, verify restart stops
- [ ] 7.5 Add test: deploy without PROCESS=true, verify no process started
- [ ] 7.6 Add test: binary validation failure prevents process start

## 8. Documentation

- [x] 8.1 Update README with long-running process documentation
- [x] 8.2 Document PROCESS=true as deployment environment variable (sent during deployment)
- [x] 8.3 Document MAX_PROCESS_TRY as server-level environment variable
- [x] 8.4 Add examples of long-running process deployment
