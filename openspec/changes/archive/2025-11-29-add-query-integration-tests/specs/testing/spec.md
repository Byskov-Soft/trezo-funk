## ADDED Requirements

### Requirement: Database Query Operation Integration Tests

The system SHALL provide integration tests for database query operations that validate query execution against a real PostgreSQL database.

#### Scenario: UpsertFunction integration tests

- **WHEN** integration tests for `UpsertFunction()` are implemented
- **THEN** tests validate inserting new function with environment variables against real database
- **AND** tests validate updating existing function (replacing binary, description, and environment variables)
- **AND** tests validate transaction rollback behavior when errors occur
- **AND** tests validate handling of empty environment variables map
- **AND** tests verify foreign key constraints between function and environment tables

#### Scenario: GetFunctionMetadata integration tests

- **WHEN** integration tests for `GetFunctionMetadata()` are implemented
- **THEN** tests validate retrieving metadata for existing function against real database
- **AND** tests validate error handling for non-existent function
- **AND** tests verify returned metadata (ID, updated_at) matches database state

#### Scenario: GetFunctionBinary integration tests

- **WHEN** integration tests for `GetFunctionBinary()` are implemented
- **THEN** tests validate retrieving binary data for existing function against real database
- **AND** tests validate error handling for non-existent function
- **AND** tests verify returned binary data matches stored data

#### Scenario: GetFunctionEnvVars integration tests

- **WHEN** integration tests for `GetFunctionEnvVars()` are implemented
- **THEN** tests validate retrieving multiple environment variables for function against real database
- **AND** tests validate returning empty map when no environment variables exist
- **AND** tests verify returned environment variables match stored data

#### Scenario: Transaction and data consistency validation

- **WHEN** integration tests for query operations are implemented
- **THEN** tests validate transaction atomicity (all operations succeed or all fail)
- **AND** tests validate data consistency across related tables (function and environment)
- **AND** tests validate foreign key CASCADE delete behavior
- **AND** tests use database transactions for test data isolation
