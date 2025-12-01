## ADDED Requirements

### Requirement: Process Enabled Column

The database schema SHALL include an optional `enabled` column for controlling whether the scheduler monitors a long-running process.

#### Scenario: Enabled column definition

- **WHEN** database schema is examined
- **THEN** `function` table includes `enabled` column of type BOOLEAN
- **AND** `enabled` column is nullable (allows NULL values)
- **AND** `enabled` column defaults to NULL (which means enabled for backward compatibility)
- **AND** `enabled` column controls whether scheduler monitors and restarts the process

#### Scenario: Enabled column semantics

- **WHEN** `enabled` is NULL or true
- **THEN** scheduler monitors the process and restarts it if it crashes
- **WHEN** `enabled` is false
- **THEN** scheduler ignores the process and does not restart it

#### Scenario: Backward compatibility

- **WHEN** existing functions are queried
- **THEN** `enabled` column is NULL for existing functions
- **AND** NULL is treated as enabled (scheduler monitors the process)
- **AND** existing function behavior is unaffected by new column

### Requirement: Process Enabled State Management Operations

The database SHALL provide operations to manage the enabled state of long-running processes.

#### Scenario: Set process enabled

- **WHEN** `SetProcessEnabled(ctx, functionID, enabled)` is called with a valid function ID and boolean value
- **THEN** `enabled` column is updated for the specified function
- **AND** operation succeeds and returns no error

#### Scenario: Get process enabled state

- **WHEN** `GetProcessEnabled(ctx, functionID)` is called with a valid function ID
- **THEN** enabled state (true, false, or NULL) is returned
- **AND** error is returned if function ID does not exist

#### Scenario: Query only enabled processes

- **WHEN** `GetAllProcessFunctions(ctx)` is called
- **THEN** only processes where `enabled IS NULL OR enabled = true` are returned
- **AND** processes where `enabled = false` are excluded from results
- **AND** scheduler uses this filtered list for monitoring

## MODIFIED Requirements

### Requirement: Query All Process Functions

The database SHALL provide a method to retrieve all functions that have active long-running processes and are enabled for monitoring.

#### Scenario: Get all enabled process functions

- **WHEN** `GetAllProcessFunctions(ctx)` is called
- **THEN** all functions with non-null `pid` values are returned
- **AND** only functions where `enabled IS NULL OR enabled = true` are included
- **AND** functions where `enabled = false` are excluded
- **AND** returned data includes function ID, name, PID, restart_count, and enabled state
- **AND** functions without processes are not included in results

#### Scenario: Empty result for no enabled processes

- **WHEN** `GetAllProcessFunctions(ctx)` is called
- **AND** no functions have active enabled processes
- **THEN** empty result set is returned
- **AND** no error is returned

