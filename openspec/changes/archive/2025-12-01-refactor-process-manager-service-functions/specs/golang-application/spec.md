## MODIFIED Requirements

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

