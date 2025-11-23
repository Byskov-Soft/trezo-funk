## ADDED Requirements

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
