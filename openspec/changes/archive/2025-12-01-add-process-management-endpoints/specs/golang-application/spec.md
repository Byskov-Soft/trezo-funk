## ADDED Requirements

### Requirement: Process Management Service

The application SHALL provide a service layer for managing long-running process lifecycle operations.

#### Scenario: Start process service method

- **WHEN** `StartProcess(ctx, functionName)` is called
- **THEN** service retrieves function from database by name
- **AND** service validates function is a long-running process
- **AND** service checks process is not already running
- **AND** service calls ProcessRunner.StartProcess with restart_count reset to 0
- **AND** MAX_PROCESS_TRY limit is bypassed (manual start only attempts once)
- **AND** service returns structured result with process status

#### Scenario: Stop process service method

- **WHEN** `StopProcess(ctx, functionName)` is called
- **THEN** service retrieves function from database by name
- **AND** service retrieves PID from database
- **AND** service calls ProcessRunner.StopProcess to stop the process
- **AND** service clears PID and resets restart_count in database
- **AND** service returns structured result

#### Scenario: Disable process service method

- **WHEN** `DisableProcess(ctx, functionName)` is called
- **THEN** service retrieves function from database by name
- **AND** service validates function is a long-running process
- **AND** service sets `enabled` column to false in database
- **AND** service returns structured result
- **AND** scheduler will no longer monitor this process

#### Scenario: Enable process service method

- **WHEN** `EnableProcess(ctx, functionName)` is called
- **THEN** service retrieves function from database by name
- **AND** service validates function is a long-running process
- **AND** service sets `enabled` column to true in database
- **AND** service returns structured result
- **AND** scheduler will monitor this process

#### Scenario: Get process overview service method

- **WHEN** `GetProcessOverview(ctx)` is called
- **THEN** service queries all functions from database
- **AND** service determines which functions are processes (have PROCESS=true or non-null PID)
- **AND** service checks process state (PID, enabled, restart_count, running status)
- **AND** service returns structured overview with all functions and their process status

#### Scenario: Error handling in process management

- **WHEN** process management operation encounters an error
- **THEN** service returns structured error information
- **AND** errors include function not found, invalid operation, process state conflicts
- **AND** service errors are mapped to appropriate HTTP status codes by handlers

### Requirement: Process Runner Manual Start Support

The ProcessRunner SHALL support manual process starts that bypass restart limits.

#### Scenario: Manual start bypasses restart limit

- **WHEN** `StartProcess` is called for a manual start (not from scheduler)
- **THEN** restart_count is reset to 0 before starting
- **AND** MAX_PROCESS_TRY limit is not checked
- **AND** process is started exactly once (no retry loop)
- **AND** if start fails, error is returned immediately

#### Scenario: Manual start resets restart count

- **WHEN** process is manually started via API endpoint
- **THEN** restart_count is explicitly set to 0 in database
- **AND** restart tracking starts fresh for this process
- **AND** scheduler will track new restart count if process crashes later

## MODIFIED Requirements

### Requirement: Process Scheduler Service Component

The application SHALL provide a scheduler service that periodically monitors long-running processes and automatically restarts failed processes.

#### Scenario: Periodic process health checks

- **WHEN** scheduler is running
- **THEN** scheduler periodically queries database for all enabled process functions (running or stopped)
- **AND** scheduler uses configurable interval (default 30 seconds)
- **AND** scheduler queries processes where `enabled IS NULL OR enabled = true`
- **AND** scheduler excludes processes where `enabled = false` from monitoring
- **AND** for each process with PID, scheduler checks if PID exists using `os.FindProcess(pid)`
- **AND** for each stopped process (no PID), scheduler starts it if under restart limit
- **AND** scheduler identifies processes that are no longer running

#### Scenario: Automatic process restart

- **WHEN** scheduler detects a process is no longer running
- **THEN** scheduler reads `MAX_PROCESS_TRY` from server configuration (defaults to 10 if not set)
- **AND** scheduler checks `restart_count` against `MAX_PROCESS_TRY` value
- **AND** if `restart_count < MAX_PROCESS_TRY`, scheduler restarts the process
- **AND** scheduler increments `restart_count` in database
- **AND** scheduler logs restart attempt

#### Scenario: Automatic process start for stopped processes

- **WHEN** scheduler queries enabled processes
- **AND** process has no PID (stopped but enabled)
- **THEN** scheduler checks `restart_count` against `MAX_PROCESS_TRY` value
- **AND** if `restart_count < MAX_PROCESS_TRY`, scheduler starts the process
- **AND** scheduler increments `restart_count` in database
- **AND** scheduler logs start attempt

#### Scenario: Restart limit enforcement

- **WHEN** scheduler detects a process is no longer running or stopped
- **AND** scheduler reads `MAX_PROCESS_TRY` from server configuration
- **AND** `restart_count >= MAX_PROCESS_TRY` (or default 10 if MAX_PROCESS_TRY not set)
- **THEN** scheduler does not attempt to restart/start the process
- **AND** scheduler sets `enabled = false` to permanently disable the process
- **AND** scheduler logs error indicating restart limit exceeded
- **AND** process remains stopped (no further restart attempts)

#### Scenario: Scheduler filters by enabled flag

- **WHEN** scheduler checks process health
- **THEN** `GetAllProcessFunctions` is called to get enabled processes
- **AND** only processes where `enabled IS NULL OR enabled = true` are monitored
- **AND** processes where `enabled = false` are ignored by scheduler
- **AND** disabled processes are not restarted even if they crash

#### Scenario: Disabled process continues running

- **WHEN** process is disabled via API endpoint
- **AND** process is currently running
- **THEN** process continues running
- **AND** scheduler stops monitoring the process
- **AND** if process crashes, scheduler does not restart it

#### Scenario: Scheduler lifecycle management

- **WHEN** application starts
- **THEN** scheduler is initialized and started in background goroutine
- **AND** scheduler runs continuously until application shutdown
- **AND** scheduler is started once (no need to check if already running)
- **WHEN** application receives shutdown signal
- **THEN** scheduler stops gracefully via context cancellation
- **AND** in-flight health checks are allowed to complete
- **AND** scheduler goroutine exits cleanly

#### Scenario: Scheduler error handling

- **WHEN** scheduler encounters errors during health checks
- **THEN** errors are logged but don't stop scheduler
- **AND** scheduler continues with next scheduled check
- **AND** individual process restart failures are logged but don't affect other processes

#### Scenario: Scheduler testability

- **WHEN** scheduler is tested
- **THEN** scheduler can be tested with mocked database and process runner
- **AND** scheduler interval can be configured for faster testing
- **AND** integration tests can verify real process monitoring and restart behavior

