## MODIFIED Requirements

### Requirement: Process Scheduler Service Component

The application SHALL provide a scheduler service that periodically monitors long-running processes and automatically restarts failed processes, and also performs file cleanup operations.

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

#### Scenario: Periodic file cleanup

- **WHEN** scheduler is running
- **THEN** scheduler periodically scans `/uploads` directory for uploaded files
- **AND** scheduler uses interval of 90 seconds for file cleanup checks
- **AND** scheduler runs file cleanup independently from process health checks
- **AND** scheduler checks filesystem modification time (mtime) for each file in `/uploads` directory
- **AND** scheduler compares file mtime against current time to determine age
- **AND** scheduler deletes files that are older than 1 minute (60 seconds) based on mtime comparison
- **AND** scheduler uses filesystem mtime for accurate second-level age determination
- **AND** scheduler logs cleanup operations (files deleted count)

#### Scenario: File cleanup error handling

- **WHEN** scheduler encounters errors during file cleanup
- **THEN** errors are logged but don't stop scheduler
- **AND** scheduler continues with next scheduled cleanup
- **AND** individual file deletion failures are logged but don't affect other files
- **AND** scheduler continues running process health checks even if cleanup fails

#### Scenario: Scheduler tick coordination

- **WHEN** scheduler is running
- **THEN** process health check tick runs every 30 seconds
- **AND** file cleanup tick runs every 90 seconds
- **AND** both ticks run independently in the same scheduler loop
- **AND** ticks may occasionally run at the same time (when 90-second interval aligns with 30-second interval)
- **AND** concurrent execution of both ticks does not cause conflicts or errors

