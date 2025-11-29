## ADDED Requirements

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

