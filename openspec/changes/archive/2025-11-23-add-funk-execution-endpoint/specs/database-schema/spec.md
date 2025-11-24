## ADDED Requirements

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

