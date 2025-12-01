## ADDED Requirements

### Requirement: Process Tracking Columns

The database schema SHALL include optional columns for tracking long-running processes.

#### Scenario: PID column definition

- **WHEN** database schema is examined
- **THEN** `function` table includes `pid` column of type INTEGER
- **AND** `pid` column is nullable (allows NULL values)
- **AND** `pid` column stores the process ID of running long-running processes

#### Scenario: Restart count column definition

- **WHEN** database schema is examined
- **THEN** `function` table includes `restart_count` column of type INTEGER
- **AND** `restart_count` column has default value of 0
- **AND** `restart_count` column tracks the number of times a process has been restarted

#### Scenario: Optional columns for existing functions

- **WHEN** existing functions are queried
- **THEN** `pid` column is NULL for functions that are not long-running processes
- **AND** `restart_count` column is 0 for functions that have never been restarted
- **AND** existing function behavior is unaffected by new columns

### Requirement: Process PID Management Operations

The database SHALL provide operations to manage process PIDs for long-running processes.

#### Scenario: Update process PID

- **WHEN** `UpdateProcessPID(ctx, functionID, pid)` is called with a valid function ID and PID
- **THEN** `pid` column is updated for the specified function
- **AND** operation succeeds and returns no error

#### Scenario: Get process PID

- **WHEN** `GetProcessPID(ctx, functionID)` is called with a valid function ID
- **THEN** PID value is returned if function has a running process
- **AND** NULL or zero value is returned if function has no running process
- **AND** error is returned if function ID does not exist

#### Scenario: Clear process PID

- **WHEN** process PID needs to be cleared (e.g., process stopped)
- **THEN** `UpdateProcessPID(ctx, functionID, 0)` or similar method sets PID to NULL
- **AND** PID is cleared from database

### Requirement: Restart Count Management Operations

The database SHALL provide operations to manage restart counts for long-running processes.

#### Scenario: Increment restart count

- **WHEN** `IncrementRestartCount(ctx, functionID)` is called with a valid function ID
- **THEN** `restart_count` column is incremented by 1
- **AND** operation succeeds and returns no error
- **AND** restart count is atomically incremented

#### Scenario: Get restart count

- **WHEN** restart count is queried for a function
- **THEN** current `restart_count` value is returned
- **AND** value reflects the number of times the process has been restarted

#### Scenario: Reset restart count

- **WHEN** process is successfully deployed or manually reset
- **THEN** `restart_count` can be reset to 0
- **AND** restart count tracking starts fresh

### Requirement: Query All Process Functions

The database SHALL provide a method to retrieve all functions that have active long-running processes.

#### Scenario: Get all process functions

- **WHEN** `GetAllProcessFunctions(ctx)` is called
- **THEN** all functions with non-null `pid` values are returned
- **AND** returned data includes function ID, name, PID, and restart_count
- **AND** functions without processes are not included in results

#### Scenario: Empty result for no processes

- **WHEN** `GetAllProcessFunctions(ctx)` is called
- **AND** no functions have active processes
- **THEN** empty result set is returned
- **AND** no error is returned

