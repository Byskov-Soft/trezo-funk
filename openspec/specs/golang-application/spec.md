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
- **AND** internal/server/router.go exists for route registration logic
- **AND** internal/server/handlers/ exists for HTTP handler functions

#### Scenario: Entry point

- **WHEN** application is started
- **THEN** cmd/server/main.go is the entry point
- **AND** main.go initializes configuration, database, and HTTP server

#### Scenario: Route registration organization

- **WHEN** route registration code is examined
- **THEN** route registration logic is located in internal/server/router.go
- **AND** router.go imports the handlers package
- **AND** router.go registers routes by calling handler functions with server instance (e.g., `router.Get("/health", handlers.Health(s))`)

#### Scenario: Handler package organization

- **WHEN** handler code is examined
- **THEN** handlers are organized in internal/server/handlers/ package
- **AND** each HTTP handler is a function that takes `*server.Server` and returns `http.HandlerFunc`
- **AND** handler files are named after their endpoint (e.g., health.go for /health endpoint)
- **AND** each handler is in its own file (one handler per file)
- **AND** server.go contains only server lifecycle methods (New, Start, Shutdown)

### Requirement: Configuration Management
The application SHALL load configuration from environment variables.

#### Scenario: Configuration loading
- **WHEN** application starts
- **THEN** environment variables are loaded from .env file in development
- **AND** configuration struct is populated with values
- **AND** required variables are validated

#### Scenario: Database configuration
- **WHEN** database connection is configured
- **THEN** DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME are read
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

