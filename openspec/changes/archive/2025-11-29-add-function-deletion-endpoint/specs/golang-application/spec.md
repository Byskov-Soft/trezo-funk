## ADDED Requirements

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

