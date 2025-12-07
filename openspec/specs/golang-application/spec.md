# golang-application Specification

## Purpose

TBD - created by archiving change add-golang-skeleton. Update Purpose after archive.

## Requirements

### Requirement: Go Module Initialization

The project SHALL use Go modules for dependency management with Go 1.25.

#### Scenario: Module initialization

- **WHEN** go.mod is examined
- **THEN** module path is set to trezo-funk
- **AND** Go version is set to 1.25

#### Scenario: Dependency declaration

- **WHEN** go.mod is reviewed
- **THEN** Chi router v5 is declared as a dependency
- **AND** pgx v5 is declared as a dependency
- **AND** godotenv is declared as a dependency

### Requirement: Project Structure

The project SHALL follow standard Go project layout conventions.

#### Scenario: Directory structure

- **WHEN** project root is examined
- **THEN** cmd/server/ directory exists for application entry point
- **AND** internal/ directory exists for private application code
- **AND** internal/server/ exists for HTTP server logic
- **AND** internal/database/ exists for database connection logic and query operations
- **AND** internal/config/ exists for configuration management
- **AND** internal/utils/ exists for shared utility functions
- **AND** internal/server/router.go exists for route registration logic
- **AND** internal/server/api/ exists for HTTP handler functions

#### Scenario: API handler organization

- **WHEN** API handler structure is examined
- **THEN** core HTTP handlers (deploy, funk, health, test, resource_delete, status) are in `internal/server/api/` root directory
- **AND** related handlers are grouped into subdirectories when they form a cohesive domain
- **AND** process management handlers (start, stop, enable, disable) are grouped in `internal/server/api/process/` subdirectory
- **AND** shared utility files (response, errors, status) remain in `internal/server/api/` root as they are used across handlers
- **AND** handler organization follows Go best practices for package structure

#### Scenario: Service package organization

- **WHEN** service packages are examined
- **THEN** each service is in its own subdirectory under `internal/server/service/`
- **AND** service directory names match service names consistently
- **AND** service packages follow consistent organization patterns
- **AND** multi-file services organize code logically (main service file, helper files when needed)

#### Scenario: Database query organization

- **WHEN** database query layer is examined
- **THEN** each query operation is in its own file with `query-` prefix in `internal/database/` package
- **AND** query interfaces are organized in `interfaces.go`
- **AND** shared types are organized in `types.go`
- **AND** query methods are receivers on `*database.DB`

#### Scenario: Utils package organization

- **WHEN** internal/utils/ package is examined
- **THEN** package contains pure utility functions with no business logic
- **AND** package has no dependencies on other internal packages (except possibly config)
- **AND** utilities are organized into focused files by domain:
  - **AND** paths.go contains file path generation and resolution utilities
  - **AND** id.go contains unique ID generation utilities
  - **AND** files.go contains file cleanup and filesystem utilities
  - **AND** http.go contains HTTP response formatting utilities
  - **AND** env.go contains environment variable manipulation utilities
  - **AND** json.go contains JSON validation utilities
- **AND** all utility functions are well-documented and tested
- **AND** utilities follow Go best practices for utility packages

#### Scenario: Utility function extraction

- **WHEN** utility functions are examined
- **THEN** file path generation utilities are in internal/utils/paths.go
- **AND** unique ID generation utilities are in internal/utils/id.go
- **AND** file cleanup utilities are in internal/utils/files.go
- **AND** error response formatting utilities are in internal/utils/http.go
- **AND** environment variable manipulation utilities are in internal/utils/env.go
- **AND** service packages and API handlers import utilities from utils package
- **AND** no utility functions remain duplicated across packages

### Requirement: Configuration Management

The application SHALL load configuration from environment variables.

#### Scenario: Configuration loading

- **WHEN** application starts
- **THEN** environment variables are loaded from .env file in development
- **AND** configuration struct is populated with values
- **AND** required variables are validated

#### Scenario: Database configuration

- **WHEN** database connection is configured
- **THEN** FUNK_DB_HOST, FUNK_DB_PORT, FUNK_DB_USER, FUNK_DB_PASSWORD, FUNK_DB_NAME are read
- **AND** connection pool settings are configurable via environment variables

#### Scenario: Server configuration

- **WHEN** HTTP server is configured
- **THEN** SERVER_PORT and SERVER_HOST are read from environment
- **AND** default values are provided (8080 for port, 0.0.0.0 for host)

### Requirement: Database Connection

The application SHALL establish a PostgreSQL connection pool using pgx.

#### Scenario: Connection pool initialization

- **WHEN** application starts
- **THEN** pgx connection pool is created with configured parameters
- **AND** connection pool has minimum 2 and maximum 10 connections
- **AND** connection health check is performed
- **AND** `DB` struct uses `DBPool` interface for pool abstraction

#### Scenario: Connection failure handling

- **WHEN** database connection fails
- **THEN** application retries with exponential backoff
- **AND** clear error message is logged
- **AND** application exits after max retries

#### Scenario: Graceful shutdown

- **WHEN** application receives shutdown signal
- **THEN** database connection pool is closed gracefully
- **AND** in-flight queries are allowed to complete

### Requirement: Error Handling

The application SHALL implement consistent error handling patterns.

#### Scenario: Error logging

- **WHEN** error occurs
- **THEN** error is logged with context (timestamp, severity, message)
- **AND** stack trace is included for critical errors

#### Scenario: Panic recovery

- **WHEN** panic occurs in HTTP handler
- **THEN** panic is recovered by middleware
- **AND** 500 Internal Server Error is returned
- **AND** error is logged with stack trace

### Requirement: Function Runner Component

The application SHALL provide a function runner component that encapsulates function execution logic, separating it from HTTP request handling concerns.

#### Scenario: Runner component structure

- **WHEN** function execution code is examined
- **THEN** a dedicated runner component exists in `internal/server/service/runner/`
- **AND** runner component provides a method to execute functions by name
- **AND** runner handles binary caching, environment variable setup, and process execution
- **AND** runner validates function output as JSON
- **AND** runner accepts database interface (`FunctionRepository`) in constructor

#### Scenario: Runner handles binary caching

- **WHEN** runner executes a function
- **THEN** runner checks if binary file exists in cache
- **AND** if binary doesn't exist, runner retrieves it from database
- **AND** runner writes binary to filesystem cache if needed
- **AND** runner uses cached binary when available

#### Scenario: Runner handles environment variables

- **WHEN** runner executes a function
- **THEN** runner retrieves environment variables from database
- **AND** runner builds environment variable slice for process execution
- **AND** runner sets environment variables in execution context

#### Scenario: Runner validates JSON output

- **WHEN** function execution completes successfully
- **THEN** runner captures STDOUT output from binary
- **AND** runner attempts to parse output as JSON
- **AND** if parsing fails, runner returns an error indicating invalid output format
- **AND** if parsing succeeds, runner returns the parsed JSON data

#### Scenario: Runner error handling

- **WHEN** function execution fails or produces invalid output
- **THEN** runner returns structured errors
- **AND** errors can be mapped to appropriate HTTP status codes by handlers
- **AND** error details are preserved for logging and debugging

#### Scenario: Runner testability

- **WHEN** function runner is tested
- **THEN** runner can be tested independently of HTTP concerns
- **AND** runner accepts `FunctionRepository` database interface for mocking
- **AND** all business logic can be tested through unit tests with mock implementations
- **AND** runner methods have clear inputs and outputs for testing
- **AND** unit tests can use mock database interfaces without real database connections

#### Scenario: Runner code organization

- **WHEN** runner service code is examined
- **THEN** runner functions are organized with single responsibilities
- **AND** file path generation logic is extracted into dedicated helper functions
- **AND** JSON file creation and cleanup operations are in separate functions
- **AND** binary caching logic is organized into focused helper functions
- **AND** process execution logic is split into command setup, execution, and output handling functions
- **AND** individual functions are focused and ideally less than 50 lines each
- **AND** no function exceeds 100 lines
- **AND** all existing behavior and test coverage is maintained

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

#### Scenario: Deployment service code organization

- **WHEN** deployment service code is examined
- **THEN** deployment service functions are organized with single responsibilities
- **AND** request parsing logic is extracted into dedicated helper functions (form parsing, field extraction, file extraction, env var parsing)
- **AND** validation logic is organized into focused helper functions
- **AND** process management logic (checking, stopping, starting) is split into separate functions
- **AND** long-running process detection and handling is in separate functions
- **AND** individual functions are focused and ideally less than 50 lines each
- **AND** no function exceeds 100 lines
- **AND** all existing behavior, error handling, and test coverage is maintained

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

### Requirement: Deletion Service Layer

The application SHALL provide a deletion service that handles function removal including database operations and filesystem cleanup.

#### Scenario: Service-based deletion

- **WHEN** deletion service is invoked with a function name
- **THEN** service queries database to get function ID
- **AND** service deletes function from database
- **AND** service performs filesystem cleanup using function ID
- **AND** service returns structured result indicating success or failure

#### Scenario: Filesystem cleanup by function ID

- **WHEN** deletion service performs filesystem cleanup
- **THEN** service uses glob pattern `/tmp/trezo-funk/<id>-*` to find all files
- **AND** service deletes all matching files (binaries and JSON payloads)
- **AND** service ensures only files for the specified function ID are deleted
- **AND** filesystem cleanup errors are logged but don't fail the deletion

#### Scenario: Deletion service interface

- **WHEN** deletion service is implemented
- **THEN** service defines `FunctionDeleter` interface for database operations
- **AND** service can be unit tested with mocked database
- **AND** service follows same architectural patterns as deployer and runner services

#### Scenario: Idempotent service behavior

- **WHEN** deletion service is called for non-existent function
- **THEN** service returns success result
- **AND** no error is propagated to caller
- **AND** filesystem cleanup is skipped (no function ID available)

### Requirement: Database Query Layer Organization

The application SHALL organize database query operations in separate files within the database package, with one query per file.

#### Scenario: Query file structure

- **WHEN** database query code is examined
- **THEN** each database query operation is in its own file with `query-` prefix in `internal/database/` package
- **AND** `query-upsert.go` contains UpsertFunction implementation and FunctionUpserter interface
- **AND** `query-metadata.go` contains GetFunctionMetadata implementation and FunctionMetadataGetter interface
- **AND** `query-binary.go` contains GetFunctionBinary implementation and FunctionBinaryGetter interface
- **AND** `query-envvars.go` contains GetFunctionEnvVars implementation and FunctionEnvVarsGetter interface
- **AND** `query-delete.go` contains DeleteFunction implementation and FunctionDeleter interface

#### Scenario: Query shared types organization

- **WHEN** query shared types are examined
- **THEN** `types.go` contains shared result types (FunctionResult, FunctionMetadata)
- **AND** `interfaces.go` contains composite interfaces (FunctionRepository)
- **AND** all query methods are receivers on `*DB` within the database package

#### Scenario: Query layer imports

- **WHEN** service layer imports are examined
- **THEN** services import `trezo-funk/internal/database` for all database types
- **AND** query interfaces (FunctionUpserter, FunctionRepository, etc.) are available from database package
- **AND** query result types (FunctionResult, FunctionMetadata) are available from database package
- **AND** DB connection type is also available from database package

#### Scenario: Query method receivers

- **WHEN** query method implementations are examined
- **THEN** all query methods are defined as receivers on `*database.DB`
- **AND** query files import parent database package to access DB type
- **AND** no new database wrapper types are introduced

### Requirement: Binary Checker Utilities

The application SHALL provide a binary checker utility package that performs comprehensive diagnostics on executable binaries to aid in debugging function execution failures.

#### Scenario: Binary checker package structure

- **WHEN** binary checker utilities are examined
- **THEN** `internal/server/service/runner/utils/` package exists
- **AND** package provides `CheckBinary` function for comprehensive binary diagnostics
- **AND** package provides structured result type containing diagnostic information

#### Scenario: ELF validation

- **WHEN** `CheckBinary` is called with a binary path
- **THEN** function validates ELF magic bytes (0x7F "ELF")
- **AND** function validates ELF header is present and correct
- **AND** function logs validation results

#### Scenario: File integrity verification

- **WHEN** `CheckBinary` is called with a binary path
- **THEN** function verifies file exists and is readable
- **AND** function verifies file is not a directory
- **AND** function checks file permissions and executability
- **AND** function logs file metadata (size, mode, permissions)

#### Scenario: Architecture detection

- **WHEN** `CheckBinary` is called with a binary path
- **THEN** function attempts to detect binary architecture using `file` command (if available)
- **AND** function attempts to detect container architecture using `uname` command (if available)
- **AND** function logs architecture information for comparison
- **AND** function handles missing tools gracefully

#### Scenario: Shared library dependency analysis

- **WHEN** `CheckBinary` is called with a binary path
- **THEN** function uses `readelf -d` to analyze dynamic section (if available)
- **AND** function identifies required shared libraries (NEEDED entries)
- **AND** function identifies required interpreter/dynamic linker (INTERP entries)
- **AND** function verifies interpreter exists on filesystem
- **AND** function logs all dependency information
- **AND** function falls back to `ldd` if readelf is unavailable

#### Scenario: Binary checker integration with runner

- **WHEN** function execution fails with "function execution failed" error
- **THEN** runner service calls `CheckBinary` to gather diagnostic information
- **AND** all diagnostic information is logged before returning error
- **AND** runner service uses binary checker utilities during binary caching validation

#### Scenario: Graceful tool availability handling

- **WHEN** `CheckBinary` is called and system tools are unavailable
- **THEN** function continues with available checks
- **AND** function logs which tools are missing
- **AND** function does not fail due to missing tools
- **AND** function returns partial diagnostic information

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

### Requirement: Process Management Service

The application SHALL provide a service layer for managing long-running process lifecycle operations.

The service SHALL be organized into multiple files within the same package for improved maintainability:

- `processmanager.go` - main service struct, types, and constructor
- `process_start.go` - start process logic
- `process_stop.go` - stop process logic
- `process_enable_disable.go` - enable/disable logic
- `process_helpers.go` - shared helper functions for validation, database operations, and environment preparation

Service methods SHALL be focused on single responsibilities and ideally kept under 50 lines each. Common patterns SHALL be extracted into reusable helper functions to reduce duplication and improve testability.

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

#### Scenario: Code organization and maintainability

- **WHEN** process management service is implemented
- **THEN** service methods are organized into logical files (start, stop, enable/disable, helpers)
- **AND** common validation patterns are extracted into helper functions
- **AND** database retrieval operations are extracted into helper functions
- **AND** environment variable preparation is handled by a dedicated helper function
- **AND** each service method is focused on a single responsibility
- **AND** functions are kept under 50 lines where possible
- **AND** all existing behavior and error handling is preserved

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

### Requirement: API Handler Utilities Organization

The application SHALL organize common API handler patterns into shared utilities within the `internal/server/api/` package to reduce duplication and improve consistency.

#### Scenario: Response utilities organization

- **WHEN** API handler code is examined
- **THEN** `internal/server/api/response.go` file exists
- **AND** file provides `RespondJSON(w, statusCode, data)` function for standardized JSON responses
- **AND** function sets Content-Type header to application/json
- **AND** function sets HTTP status code
- **AND** function encodes data as JSON
- **AND** all handlers use this utility instead of manual JSON encoding

#### Scenario: Error handling utilities organization

- **WHEN** API handler code is examined
- **THEN** `internal/server/api/errors.go` file exists
- **AND** file provides error handling functions that map service errors to HTTP responses
- **AND** `HandleDeploymentError(w, err)` maps deployer.DeploymentError to appropriate HTTP status codes
- **AND** `HandleDeletionError(w, err)` maps deleter.DeletionError to appropriate HTTP status codes
- **AND** `HandleProcessManagementError(w, err)` maps processmanager.ProcessManagementError to appropriate HTTP status codes
- **AND** all error handlers use `utils.RespondError` for consistent error response format
- **AND** error handlers log appropriate errors before responding
- **AND** no duplicate error handling functions exist in individual handler files

#### Scenario: Handler refactoring

- **WHEN** API handlers are examined
- **THEN** handlers use shared response utilities from `response.go` instead of manual JSON encoding
- **AND** handlers use shared error handlers from `errors.go` instead of local error handling functions
- **AND** all existing API behavior and response formats are preserved
- **AND** error response formats remain consistent across all endpoints

#### Scenario: Utility testability

- **WHEN** API handler utilities are tested
- **THEN** response utilities have unit tests verifying correct header and status code setting
- **AND** error handling utilities have unit tests verifying correct error-to-status-code mapping
- **AND** utilities can be tested independently of HTTP handlers
- **AND** all existing handler tests continue to pass after refactoring

### Requirement: Internal Key Pool Management

The application SHALL provide an internal key pool management component for secure function-to-function communication.

#### Scenario: InternalKeyManager service structure

- **WHEN** InternalKeyManager service is examined
- **THEN** service exists in `internal/server/service/internalkeymanager/internalkeymanager.go`
- **AND** service follows existing service patterns (similar to ProcessRunner, FunctionRunner)
- **AND** service provides thread-safe key pool management
- **AND** service initializes pool with fixed size of 50 keys on creation via `New()` constructor
- **AND** service generates cryptographically secure random keys

#### Scenario: Key pool initialization

- **WHEN** InternalKeyManager service is created
- **THEN** pool is initialized with fixed size of 50 keys (not configurable)
- **AND** all keys are initially unlocked and available for allocation
- **AND** each key is a 64-character hexadecimal string
- **AND** keys are generated using cryptographically secure random number generation

#### Scenario: Key allocation

- **WHEN** key is requested from the pool for function execution
- **THEN** component returns the oldest available unlocked key
- **AND** key is locked (marked as in use)
- **AND** key is associated with the function ID and function name
- **AND** locked key cannot be allocated to another function execution

#### Scenario: Orphaned key detection

- **WHEN** key is requested for a function ID/name
- **THEN** component checks if there's already a locked key associated with that function ID/name
- **AND** if locked key is found, it is identified as potentially orphaned
- **AND** orphaned key can be removed and replaced with a new unlocked key

#### Scenario: Key cleanup before process start

- **WHEN** process is started (initial start, restart after crash, or server startup)
- **THEN** system checks if there's a locked key already associated with that function ID/name
- **AND** if locked key is found, it is removed from the pool
- **AND** a new unlocked key is generated and added to the pool (maintaining pool size)
- **AND** system then gets the oldest available unlocked key from the pool
- **AND** that key is locked and associated with the function ID/name

#### Scenario: Key release for regular functions

- **WHEN** regular function execution completes (success or failure)
- **THEN** key is unlocked and released back to the pool
- **AND** key becomes available for future allocations
- **AND** function association is cleared from the key

#### Scenario: Key removal and replacement

- **WHEN** locked key is removed from pool (e.g., orphaned key cleanup)
- **THEN** a new unlocked key is generated
- **AND** new key is added to the pool
- **AND** pool size is maintained (removed key is replaced, not just deleted)

#### Scenario: Key release for long-running processes

- **WHEN** long-running process is started with `PROCESS=true`
- **THEN** key remains locked while process is running
- **AND** key is not released immediately after process start
- **WHEN** process exits (normal exit or crash)
- **THEN** key is unlocked and released back to the pool
- **AND** key becomes available for future allocations
- **AND** function association is cleared from the key

#### Scenario: Thread-safe key management

- **WHEN** multiple function executions request keys concurrently
- **THEN** key pool operations are protected by mutex
- **AND** no two executions receive the same key simultaneously
- **AND** key allocation and release operations are atomic

#### Scenario: Key pool lifecycle

- **WHEN** server starts
- **THEN** internal key pool is initialized with fixed size
- **AND** pool is available to function runner and process runner services
- **AND** pool persists for the lifetime of the server process

#### Scenario: Key format and security

- **WHEN** key is generated
- **THEN** key is exactly 64 characters long
- **AND** key contains only hexadecimal characters (0-9, a-f)
- **AND** key is generated using cryptographically secure random number generation
- **AND** keys are unique within the pool

#### Scenario: Key validation for internal function calls

- **WHEN** `ValidateKey(key string) (bool, error)` is called with a key string
- **THEN** method searches the key pool for a matching key
- **AND** if key is not found in pool, method returns `false, nil` (key is invalid)
- **AND** if key is found but is unlocked, method returns `false, nil` (key is suspicious, may have been leaked)
- **AND** if key is found and is locked, method returns `true, nil` (key is valid)
- **AND** if key is valid (locked), method removes the key from the pool
- **AND** method generates a new unlocked key and adds it to the pool (maintaining pool size)
- **AND** key validation is thread-safe (protected by mutex)

#### Scenario: Key consumption on validation

- **WHEN** key is validated for an internal function call and is found to be valid (locked)
- **THEN** validated key is removed from the pool
- **AND** a new unlocked key is generated and added to the pool
- **AND** pool size is maintained (removed key is replaced)
- **AND** key cannot be reused after validation

### Requirement: JWT Manager Service

The application SHALL provide a JWT manager service component that handles token generation and validation.

#### Scenario: JWT manager service structure

- **WHEN** JWT manager code is examined
- **THEN** `internal/server/service/jwtmanager/` directory exists
- **AND** service provides a `JWTManager` struct
- **AND** service accepts JWT configuration (secret, expiration) in constructor
- **AND** service provides `GenerateToken` method for creating JWTs
- **AND** service provides `ValidateToken` method for verifying JWTs

#### Scenario: Token generation

- **WHEN** `GenerateToken(userID string, claims map[string]interface{})` is called
- **THEN** service creates JWT with standard claims:
  - `sub`: userID parameter
  - `iat`: current timestamp
  - `exp`: current timestamp plus configured expiration
- **AND** custom claims from parameter are merged into token
- **AND** token is signed using HMAC-SHA256 with configured secret
- **AND** signed token string is returned

#### Scenario: Token validation

- **WHEN** `ValidateToken(tokenString string)` is called
- **THEN** service parses token string
- **AND** service verifies signature using configured secret
- **AND** service checks token is not expired (`exp` claim)
- **AND** if valid, returns parsed claims including `sub` (user ID)
- **AND** if invalid, returns error with reason (expired, invalid signature, malformed)

#### Scenario: Claims struct

- **WHEN** JWT manager types are examined
- **THEN** `Claims` struct is defined with:
  - `UserID` (string) - from `sub` claim
  - `ExpiresAt` (time.Time) - from `exp` claim
  - `IssuedAt` (time.Time) - from `iat` claim
  - `Custom` (map[string]interface{}) - custom claims from login function

#### Scenario: JWT manager testability

- **WHEN** JWT manager is tested
- **THEN** service can be tested with known secret and expiration
- **AND** token generation produces valid, parseable tokens
- **AND** token validation correctly identifies expired and invalid tokens
- **AND** all edge cases are tested (missing claims, tampered tokens)

#### Scenario: JWT manager nil handling

- **WHEN** JWT manager is not initialized (JWT_SECRET not configured)
- **THEN** service is nil
- **AND** callers must check for nil before using service
- **AND** auth endpoint returns 503 when JWT manager is nil

### Requirement: Auth Handler Component

The application SHALL provide an auth handler component for the login endpoint.

#### Scenario: Auth handler structure

- **WHEN** auth handler code is examined
- **THEN** `internal/server/api/auth.go` file exists
- **AND** handler provides `Login` function that returns `http.HandlerFunc`
- **AND** handler accepts JWT manager and function runner as dependencies
- **AND** handler executes "login" function and processes result

#### Scenario: Login response parsing

- **WHEN** auth handler processes login function output
- **THEN** handler parses JSON output from login function
- **AND** handler checks for `login` field (required)
- **AND** handler checks for `user_id` field (required on success)
- **AND** handler extracts optional `claims` field
- **AND** handler extracts optional `reason` field (on failure)

#### Scenario: Auth handler error handling

- **WHEN** auth handler encounters errors
- **THEN** function execution errors return 500 Internal Server Error
- **AND** login function not found returns 503 Service Unavailable
- **AND** invalid login function response returns 500 Internal Server Error
- **AND** login failure returns 401 Unauthorized with reason
