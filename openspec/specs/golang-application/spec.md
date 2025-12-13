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

The application SHALL provide a function runner service component that handles synchronous function execution including binary caching, environment setup, execution, and output validation.

#### Scenario: Function execution with environment variables

- **WHEN** function runner executes a function
- **THEN** service retrieves all environment variables from database (including all `META_*` variables)
- **AND** service passes all environment variables (including all metadata variables) to the function
- **AND** service injects `INTERNAL_KEY` if internal key manager is configured
- **AND** service injects `PROTOCOL` environment variable
- **AND** service executes binary with all environment variables set
- **AND** service validates function output as JSON

### Requirement: Deployment Service Component

The application SHALL provide a deployment service component that handles function deployment business logic, separate from HTTP request/response concerns.

#### Scenario: Service structure and dependencies

- **WHEN** deployment service is examined
- **THEN** service provides a `DeploymentService` struct
- **AND** service accepts database interface (`FunctionUpserter`) in constructor
- **AND** service accepts process runner interface in constructor
- **AND** service provides a `Deploy` method for handling deployments

#### Scenario: Service-Based Form Processing

- **WHEN** deployment service processes a deployment request
- **THEN** service parses multipart form data
- **AND** service extracts name, description, binary file, and environment variables
- **AND** service detects `META_TYPE` in environment variables
- **AND** service validates all required fields and data formats
- **AND** service returns structured request data or validation errors

#### Scenario: Service-Based Validation

- **WHEN** deployment service validates deployment request
- **THEN** service uses go-playground/validator for struct validation
- **AND** service validates file presence and non-empty binary data
- **THEN** service validates environment variable JSON format
- **AND** service validates `META_TYPE` value (only allows `default`, `process`, `upload-handler`)
- **AND** if `META_TYPE` is not provided, service returns validation error
- **AND** if `META_TYPE` has unknown value, service returns validation error
- **AND** service returns structured validation errors when validation fails

#### Scenario: Service-Based Database Operations

- **WHEN** deployment service performs database operations
- **THEN** service calls database upsert function with deployment data
- **THEN** service handles database errors and transaction rollbacks
- **AND** service returns structured result with function metadata
- **AND** service indicates whether deployment was insert or update
- **AND** all environment variables (including all `META_*` prefixed variables) are stored in database
- **AND** no environment variables are filtered out before storing

#### Scenario: Long-running process handling

- **WHEN** deployment service processes deployment with `META_TYPE=process`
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
- **AND** `META_TYPE` validation errors are returned as validation errors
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
- **AND** metadata type detection and validation is in separate functions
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

#### Scenario: Service structure

- **WHEN** process runner service is examined
- **THEN** service provides a `ProcessRunner` struct
- **AND** service accepts database interface and internal key manager in constructor
- **AND** service provides methods to start and stop long-running processes

#### Scenario: Start long-running process

- **WHEN** process runner starts a long-running process
- **THEN** service performs full binary validation (filesystem checks)
- **AND** service writes binary to process cache directory
- **AND** service retrieves all environment variables from database (including all `META_*` variables)
- **AND** service passes all environment variables (including all metadata variables) to the process
- **AND** service spawns process detached (doesn't wait for completion)
- **AND** service stores process PID in database
- **AND** service handles process exit and cleanup (releases internal key, clears PID)

#### Scenario: Stop long-running process

- **WHEN** process runner stops a long-running process
- **THEN** service sends SIGTERM for graceful shutdown
- **AND** service sends SIGKILL if process doesn't terminate within timeout
- **AND** service clears PID from database
- **AND** service handles process not found errors gracefully

### Requirement: Process Scheduler Service Component

The application SHALL provide a scheduler service that periodically monitors long-running processes and automatically restarts failed processes.

#### Scenario: Process identification

- **WHEN** scheduler identifies processes to monitor
- **THEN** scheduler queries database for all functions
- **AND** scheduler checks environment variables for `META_TYPE=process`
- **AND** scheduler includes functions with `META_TYPE=process` in monitoring list
- **AND** scheduler excludes functions without `META_TYPE=process` from monitoring

### Requirement: Process Management Service

The application SHALL provide a service layer for managing long-running process lifecycle operations.

#### Scenario: Get process overview service method

- **WHEN** `GetProcessOverview(ctx)` is called
- **THEN** service queries all functions from database
- **AND** service determines which functions are processes (have `META_TYPE=process` in environment variables or non-null PID)
- **AND** service checks process state (PID, enabled, restart_count, running status)
- **AND** service returns structured overview with all functions and their process status

#### Scenario: Process start validation

- **WHEN** process management service starts a process
- **THEN** service validates function exists in database
- **AND** service validates function has `META_TYPE=process` in environment variables
- **AND** service validates process is not already running
- **AND** service returns error if function is not a process

#### Scenario: Process stop validation

- **WHEN** process management service stops a process
- **THEN** service validates function exists in database
- **AND** service validates function has `META_TYPE=process` in environment variables
- **AND** service validates process is currently running
- **AND** service returns error if function is not a process or not running

#### Scenario: Process enable/disable validation

- **WHEN** process management service enables or disables a process
- **THEN** service validates function exists in database
- **AND** service validates function has `META_TYPE=process` in environment variables
- **AND** service returns error if function is not a process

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
- **AND** metadata type detection is handled by a dedicated helper function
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

The application SHALL provide an internal key management service that generates, allocates, and manages cryptographic keys for function-to-function communication.

#### Scenario: Key release for long-running processes

- **WHEN** long-running process is started with `META_TYPE=process`
- **THEN** key remains locked while process is running
- **AND** key is not released immediately after process start
- **WHEN** process exits (normal exit or crash)
- **THEN** key is unlocked and released back to the pool
- **AND** key becomes available for future allocations
- **AND** function association is cleared from the key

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

### Requirement: BounceManager Service Component

The application SHALL provide a BounceManager service component that determines whether function execution requests should be rejected based on server state.

#### Scenario: BounceManager service structure

- **WHEN** BounceManager service code is examined
- **THEN** `internal/server/service/bouncemanager/` directory exists
- **AND** `bouncemanager.go` file exists in the directory
- **AND** service provides `BounceManager` struct
- **AND** service provides package-level singleton pattern with `createBounceManager()` and `getBounceManager()` functions
- **AND** `createBounceManager()` initializes the singleton instance
- **AND** `getBounceManager()` returns the singleton instance (or nil if not initialized)

#### Scenario: Bounce method signature

- **WHEN** BounceManager service is examined
- **THEN** service provides `Bounce(envVars map[string]string) (bool, string)` method
- **AND** method receives all environment variables that will be passed to the function (excluding SRV\_ prefixed variables which are server-provided)
- **AND** method returns boolean indicating whether to bounce the request
- **AND** method returns string containing bounce message (empty if no bounce)

#### Scenario: Update method signature

- **WHEN** BounceManager service is examined
- **THEN** service provides `Update(envVars map[string]string)` method
- **AND** method receives all environment variables that were passed to the function (excluding SRV\_ prefixed variables which are server-provided)
- **AND** method adjusts counts or metrics based on function execution
- **AND** method has no return value

#### Scenario: Initial bounce implementation

- **WHEN** BounceManager.Bounce() is called
- **THEN** method returns `false` (no bounce)
- **AND** method returns empty string for bounce message
- **AND** bounce logic is placeholder for future implementation

#### Scenario: Initial update implementation

- **WHEN** BounceManager.Update() is called
- **THEN** method executes without error
- **AND** method may track metrics for future bounce logic
- **AND** update logic is placeholder for future implementation

#### Scenario: BounceManager initialization

- **WHEN** server initializes
- **THEN** BounceManager singleton is created using `bouncemanager.createBounceManager()`
- **AND** singleton is initialized in `internal/server/server.go`
- **AND** singleton is accessible via `bouncemanager.getBounceManager()` from any package

#### Scenario: BounceManager integration in handlers

- **WHEN** API handlers are examined
- **THEN** Funk handler calls `bouncemanager.getBounceManager()` to access singleton
- **AND** Login handler calls `bouncemanager.getBounceManager()` to access singleton
- **AND** SignUp handler calls `bouncemanager.getBounceManager()` to access singleton
- **AND** Upload handler calls `bouncemanager.getBounceManager()` to access singleton
- **AND** handlers call BounceManager.Bounce() before function execution
- **AND** handlers call BounceManager.Update() after function execution
- **AND** handlers do not receive BounceManager as function parameter

