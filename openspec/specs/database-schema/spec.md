# database-schema Specification

## Purpose
TBD - created by archiving change add-database-schema. Update Purpose after archive.
## Requirements
### Requirement: Database Schema Definition

The application SHALL define a database schema for storing function executables and environment variables in a `schema.go` file.

#### Scenario: Schema file location

- **WHEN** database package is examined
- **THEN** `internal/database/schema.go` file exists
- **AND** schema.go contains SQL DDL statements for table creation

#### Scenario: Function table definition

- **WHEN** schema.go is examined
- **THEN** `function` table is defined with the following columns:
- **AND** `id` column exists as SERIAL PRIMARY KEY
- **AND** `created_at` column exists as TIMESTAMP with NOT NULL constraint
- **AND** `updated_at` column exists as TIMESTAMP with NOT NULL constraint
- **AND** `name` column exists as TEXT with NOT NULL constraint
- **AND** `description` column exists as TEXT (nullable)
- **AND** `binary` column exists as BYTEA for storing executable binary data

#### Scenario: Environment table definition

- **WHEN** schema.go is examined
- **THEN** `environment` table is defined with the following columns:
- **AND** `id` column exists as SERIAL PRIMARY KEY
- **AND** `function_id` column exists as INTEGER with NOT NULL constraint
- **AND** `function_id` column has a FOREIGN KEY constraint referencing `function(id)`
- **AND** `key` column exists as TEXT with NOT NULL constraint
- **AND** `value` column exists as TEXT (nullable)

#### Scenario: Table relationship

- **WHEN** schema.go is examined
- **THEN** `environment` table has a foreign key relationship to `function` table
- **AND** foreign key constraint ensures referential integrity between environment and function tables
- **AND** multiple environment records can reference the same function (one-to-many relationship)

#### Scenario: Schema documentation

- **WHEN** schema.go is examined
- **THEN** each table definition includes GoDoc comments describing its purpose
- **AND** column definitions include comments where necessary for clarity

### Requirement: Schema Initialization

The application SHALL automatically initialize the database schema on startup, creating tables if they do not exist.

#### Scenario: Schema initialization function

- **WHEN** schema.go is examined
- **THEN** `InitializeSchema(ctx context.Context, db *DB) error` function exists
- **AND** function executes CREATE TABLE IF NOT EXISTS statements for function and environment tables
- **AND** function returns error if schema creation fails

#### Scenario: Automatic initialization on startup

- **WHEN** application starts and database connection is established
- **THEN** schema initialization function is called automatically
- **AND** tables are created if they do not exist
- **AND** application continues startup if tables already exist (no error)
- **AND** application fails to start if schema initialization fails

#### Scenario: Idempotent schema creation

- **WHEN** schema initialization is called multiple times
- **THEN** no errors occur if tables already exist
- **AND** existing tables and data remain unchanged
- **AND** schema initialization completes successfully

### Requirement: Function Upsert Operation

The application SHALL provide a database function to insert or update a function and its environment variables atomically.

#### Scenario: Insert new function

- **WHEN** `UpsertFunction()` is called with a function name that does not exist in the database
- **THEN** new function record is inserted into `function` table with:
  - Provided name, description, and binary data
  - Auto-generated `id` (SERIAL)
  - `created_at` and `updated_at` timestamps set to current time
- **AND** all provided environment variables are inserted into `environment` table
- **AND** function ID is returned

#### Scenario: Update existing function

- **WHEN** `UpsertFunction()` is called with a function name that already exists in the database
- **THEN** existing function record is updated with:
  - New binary data
  - New description (if provided)
  - `updated_at` timestamp set to current time
  - `created_at` timestamp unchanged
  - Function `id` unchanged
- **AND** all existing environment variables for the function are deleted
- **AND** all new environment variables from the request are inserted
- **AND** function ID is returned

#### Scenario: Transactional consistency

- **WHEN** `UpsertFunction()` is called
- **THEN** all database operations (function insert/update, environment variable delete/insert) are executed within a single transaction
- **AND** if any operation fails, all changes are rolled back
- **AND** database remains in consistent state (no partial updates)

#### Scenario: Environment variable replacement

- **WHEN** `UpsertFunction()` updates an existing function
- **THEN** all environment variables associated with the function are deleted before inserting new ones
- **AND** foreign key constraint ensures environment variables are properly associated with function
- **AND** unique constraint on (function_id, key) prevents duplicate environment variable keys per function

#### Scenario: Empty environment variables

- **WHEN** `UpsertFunction()` is called with an empty environment variables map
- **THEN** function is inserted/updated successfully
- **AND** if updating existing function, all old environment variables are deleted
- **AND** no environment variable records are inserted

#### Scenario: Error handling

- **WHEN** `UpsertFunction()` encounters a database error
- **THEN** transaction is rolled back
- **AND** error is returned to caller
- **AND** no partial changes are committed to database

#### Scenario: Binary data storage

- **WHEN** `UpsertFunction()` stores function binary data
- **THEN** binary data is stored in `function.binary` BYTEA column
- **AND** binary data is preserved exactly as provided (no encoding/decoding)
- **AND** binary data can be retrieved unchanged

### Requirement: Function Metadata Query

The application SHALL provide a database function to retrieve function ID and updated_at timestamp by function name.

#### Scenario: Retrieve function metadata by name

- **WHEN** `GetFunctionMetadata(ctx, name)` is called with an existing function name
- **THEN** function ID and updated_at timestamp are returned
- **AND** error is nil

#### Scenario: Function not found

- **WHEN** `GetFunctionMetadata(ctx, name)` is called with a function name that doesn't exist
- **THEN** error is returned indicating function not found (e.g., pgx.ErrNoRows)
- **AND** no metadata is returned

#### Scenario: Database error during metadata query

- **WHEN** `GetFunctionMetadata(ctx, name)` is called
- **AND** database connection or query fails
- **THEN** error is returned with details about the failure

### Requirement: Function Binary Query

The application SHALL provide a database function to retrieve function binary data by function ID.

#### Scenario: Retrieve binary by ID

- **WHEN** `GetFunctionBinary(ctx, id)` is called with a valid function ID
- **THEN** binary data (BYTEA) is returned
- **AND** error is nil
- **AND** binary data matches what was stored in the database

#### Scenario: Function ID not found

- **WHEN** `GetFunctionBinary(ctx, id)` is called with a non-existent function ID
- **THEN** error is returned indicating function not found
- **AND** no binary data is returned

#### Scenario: Database error during binary query

- **WHEN** `GetFunctionBinary(ctx, id)` is called
- **AND** database connection or query fails
- **THEN** error is returned with details about the failure

### Requirement: Function Environment Variables Query

The application SHALL provide a database function to retrieve all environment variables for a function by function ID.

#### Scenario: Retrieve environment variables by function ID

- **WHEN** `GetFunctionEnvVars(ctx, id)` is called with a valid function ID
- **THEN** map of environment variable key-value pairs is returned
- **AND** error is nil
- **AND** all environment variables associated with the function are included

#### Scenario: Function with no environment variables

- **WHEN** `GetFunctionEnvVars(ctx, id)` is called with a function ID that has no environment variables
- **THEN** empty map is returned
- **AND** error is nil

#### Scenario: Function ID not found

- **WHEN** `GetFunctionEnvVars(ctx, id)` is called with a non-existent function ID
- **THEN** error is returned indicating function not found
- **AND** no environment variables are returned

#### Scenario: Database error during environment variables query

- **WHEN** `GetFunctionEnvVars(ctx, id)` is called
- **AND** database connection or query fails
- **THEN** error is returned with details about the failure

### Requirement: Function Deletion Operation

The application SHALL provide a database function to delete a function and its environment variables atomically.

#### Scenario: Delete function by name

- **WHEN** `DeleteFunction(ctx, name)` is called with an existing function name
- **THEN** function record is deleted from `function` table
- **AND** all environment variables associated with the function are automatically deleted via CASCADE constraint
- **AND** function ID is returned for filesystem cleanup purposes
- **AND** error is nil

#### Scenario: Delete non-existent function

- **WHEN** `DeleteFunction(ctx, name)` is called with a function name that doesn't exist
- **THEN** no error is returned (idempotent behavior)
- **AND** no database changes occur
- **AND** function ID returned is 0 (indicating no deletion occurred)

#### Scenario: CASCADE delete of environment variables

- **WHEN** function is deleted from database
- **THEN** foreign key constraint `ON DELETE CASCADE` automatically deletes all environment variables
- **AND** no explicit DELETE statement for environment table is needed
- **AND** deletion is atomic within the transaction

#### Scenario: Transactional deletion

- **WHEN** `DeleteFunction(ctx, name)` is called
- **THEN** deletion operation is executed within database transaction context
- **AND** if deletion fails, no changes are committed
- **AND** database remains in consistent state

#### Scenario: Database error during deletion

- **WHEN** `DeleteFunction(ctx, name)` encounters a database error
- **THEN** error is returned to caller
- **AND** no changes are committed to database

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

