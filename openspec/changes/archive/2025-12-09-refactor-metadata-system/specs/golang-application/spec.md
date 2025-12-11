## MODIFIED Requirements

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

### Requirement: Process Scheduler Service Component

The application SHALL provide a scheduler service that periodically monitors long-running processes and automatically restarts failed processes.

#### Scenario: Process identification

- **WHEN** scheduler identifies processes to monitor
- **THEN** scheduler queries database for all functions
- **AND** scheduler checks environment variables for `META_TYPE=process`
- **AND** scheduler includes functions with `META_TYPE=process` in monitoring list
- **AND** scheduler excludes functions without `META_TYPE=process` from monitoring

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

