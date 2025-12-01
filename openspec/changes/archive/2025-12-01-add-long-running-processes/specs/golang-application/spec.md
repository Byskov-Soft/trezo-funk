## ADDED Requirements

### Requirement: Process Runner Service Component

The application SHALL provide a process runner service component that handles spawning and managing long-running processes, separate from synchronous function execution.

#### Scenario: Process runner service structure

- **WHEN** process runner code is examined
- **THEN** `internal/server/service/processrunner/` directory exists
- **AND** service provides a `ProcessRunner` struct
- **AND** service accepts database interface for PID management in constructor
- **AND** service provides methods to start and stop long-running processes

#### Scenario: Start long-running process

- **WHEN** `StartProcess(ctx, functionID, binaryData, envVars)` is called
- **THEN** service performs full binary validation using `binary.CheckBinary()` on filesystem
- **AND** if validation fails, service returns error before starting process
- **AND** if validation succeeds, service writes binary to filesystem
- **AND** service spawns process using `exec.Command` with detached execution
- **AND** service captures PID from `cmd.Process.Pid`
- **AND** service stores PID in database using `UpdateProcessPID()`
- **AND** process runs independently (not waited for)

#### Scenario: Full binary validation before process start

- **WHEN** process runner starts a long-running process
- **THEN** binary is written to temporary filesystem location
- **AND** `binary.CheckBinary()` is called to perform comprehensive filesystem validation
- **AND** validation checks architecture, dependencies, interpreter, and file integrity
- **AND** if validation fails, process is not started and error is returned
- **AND** if validation succeeds, process is started

#### Scenario: Stop existing process

- **WHEN** `StopProcess(ctx, functionID, pid)` is called with valid PID
- **THEN** service sends SIGTERM signal to process
- **AND** service waits up to 5 seconds for graceful shutdown
- **AND** if process is still running after timeout, service sends SIGKILL signal
- **AND** service clears PID from database after stopping
- **AND** service handles cases where process no longer exists gracefully

#### Scenario: Process runner error handling

- **WHEN** process runner encounters errors
- **THEN** service returns structured errors for different failure types
- **AND** binary validation errors are distinguished from process start errors
- **AND** process stop errors are logged but don't fail the operation
- **AND** errors provide sufficient detail for debugging

#### Scenario: Process runner testability

- **WHEN** process runner is tested
- **THEN** service can be tested independently of HTTP concerns
- **AND** service accepts database interface for mocking
- **AND** process operations can be tested with real process spawning in integration tests
- **AND** unit tests can use mock database and process operations

### Requirement: Process Scheduler Service Component

The application SHALL provide a scheduler service that periodically monitors long-running processes and automatically restarts failed processes.

#### Scenario: Scheduler service structure

- **WHEN** scheduler code is examined
- **THEN** `internal/server/service/scheduler/` directory exists
- **AND** service provides a `ProcessScheduler` struct
- **AND** service accepts database interface and process runner in constructor
- **AND** service runs in background goroutine

#### Scenario: Periodic process health checks

- **WHEN** scheduler is running
- **THEN** scheduler periodically queries database for all functions with non-null PID
- **AND** scheduler uses configurable interval (default 30 seconds)
- **AND** for each process, scheduler checks if PID exists using `os.FindProcess(pid)`
- **AND** scheduler identifies processes that are no longer running

#### Scenario: Automatic process restart

- **WHEN** scheduler detects a process is no longer running
- **THEN** scheduler reads `MAX_PROCESS_TRY` from server configuration (defaults to 10 if not set)
- **AND** scheduler checks `restart_count` against `MAX_PROCESS_TRY` value
- **AND** if `restart_count < MAX_PROCESS_TRY`, scheduler restarts the process
- **AND** scheduler increments `restart_count` in database
- **AND** scheduler logs restart attempt

#### Scenario: Restart limit enforcement

- **WHEN** scheduler detects a process is no longer running
- **AND** scheduler reads `MAX_PROCESS_TRY` from server configuration
- **AND** `restart_count >= MAX_PROCESS_TRY` (or default 10 if MAX_PROCESS_TRY not set)
- **THEN** scheduler does not attempt to restart the process
- **AND** scheduler logs error indicating restart limit exceeded
- **AND** process remains stopped (no further restart attempts)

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

## MODIFIED Requirements

### Requirement: Deployment Service Component

The application SHALL provide a deployment service component that encapsulates deployment business logic, separating it from HTTP request handling concerns.

#### Scenario: Service Structure

- **WHEN** deployment service code is examined
- **THEN** `internal/server/service/deployer/deployer.go` file exists
- **AND** service provides a `DeploymentService` struct
- **AND** service accepts database interface (`FunctionUpserter`) in constructor
- **AND** service accepts process runner interface in constructor
- **AND** service provides a `Deploy` method for handling deployments

#### Scenario: Service-Based Form Processing

- **WHEN** deployment service processes a deployment request
- **THEN** service parses multipart form data
- **AND** service extracts name, description, binary file, and environment variables
- **AND** service detects `PROCESS=true` in environment variables
- **AND** service validates all required fields and data formats
- **AND** service returns structured request data or validation errors

#### Scenario: Service-Based Validation

- **WHEN** deployment service validates deployment request
- **THEN** service uses go-playground/validator for struct validation
- **AND** service validates file presence and non-empty binary data
- **THEN** service validates environment variable JSON format
- **AND** service returns structured validation errors when validation fails

#### Scenario: Service-Based Database Operations

- **WHEN** deployment service performs database operations
- **THEN** service calls database upsert function with deployment data
- **THEN** service handles database errors and transaction rollbacks
- **AND** service returns structured result with function metadata
- **AND** service indicates whether deployment was insert or update

#### Scenario: Long-running process handling

- **WHEN** deployment service processes deployment with `PROCESS=true`
- **AND** function already exists with a running process
- **THEN** service calls process runner to stop existing process using stored PID
- **AND** after successful database upsert, service calls process runner to start new process
- **AND** service handles process start errors and returns deployment error if start fails

#### Scenario: Service Error Handling

- **WHEN** deployment service encounters errors
- **THEN** service returns structured error types for different error categories
- **AND** parsing errors are distinguished from validation errors
- **AND** database errors are distinguished from business logic errors
- **AND** process start errors are returned as deployment errors
- **AND** service provides error details suitable for HTTP response mapping

#### Scenario: Service Testability

- **WHEN** deployment service is tested
- **THEN** service can be tested independently of HTTP concerns
- **AND** service accepts `FunctionUpserter` database interface for mocking
- **AND** service accepts process runner interface for mocking
- **AND** all business logic can be tested through unit tests with mock implementations
- **AND** service methods have clear inputs and outputs for testing
- **AND** unit tests can use mock database and process runner interfaces without real connections

### Requirement: Service Layer Organization

The application SHALL organize business logic services in a dedicated service directory, separate from the HTTP API layer.

#### Scenario: Service directory structure

- **WHEN** server directory structure is examined
- **THEN** internal/server/service/ directory exists
- **AND** business logic services are organized under internal/server/service/
- **AND** each service is in its own subdirectory (e.g., service/deployer/, service/runner/, service/processrunner/, service/scheduler/)

#### Scenario: Process runner service location

- **WHEN** process runner code is examined
- **THEN** process runner service exists in internal/server/service/processrunner/
- **AND** service provides process management logic separate from HTTP concerns

#### Scenario: Scheduler service location

- **WHEN** scheduler code is examined
- **THEN** scheduler service exists in internal/server/service/scheduler/
- **AND** service provides process monitoring and restart logic separate from HTTP concerns

