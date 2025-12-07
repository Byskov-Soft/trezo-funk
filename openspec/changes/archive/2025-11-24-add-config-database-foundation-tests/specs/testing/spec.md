# Testing Specification

## Purpose

This specification defines the testing strategy and requirements for the trezo-funk application, organized into logical batches that build upon each other.

## ADDED Requirements

### Requirement: Unit Test Infrastructure

The application SHALL provide unit testing infrastructure for testing individual components in isolation.

#### Scenario: Testing dependencies

- **WHEN** testing dependencies are examined
- **THEN** standard Go testing package is used
- **AND** database mocking library (pgxmock or similar) is available for unit tests
- **AND** test helper utilities are available for common test patterns

#### Scenario: Test file organization

- **WHEN** test files are examined
- **THEN** test files follow Go conventions (`*_test.go` in same package)
- **AND** test functions use `TestXxx` naming pattern
- **AND** table-driven tests are used for multiple scenarios
- **AND** subtests (`t.Run()`) are used for better organization

### Requirement: Configuration Unit Tests

The application SHALL have unit tests for configuration loading and validation.

#### Scenario: Configuration loading tests

- **WHEN** configuration tests are run
- **THEN** `Load()` is tested with all environment variables set
- **AND** `Load()` is tested with missing environment variables (verifies defaults)
- **AND** `Load()` is tested with invalid integer values (verifies default fallback)
- **AND** `Load()` is tested with invalid duration values (verifies default fallback)

#### Scenario: Configuration validation tests

- **WHEN** configuration validation tests are run
- **THEN** `Validate()` is tested with all required fields present (succeeds)
- **AND** `Validate()` is tested with missing FUNK_DB_USER (returns error)
- **AND** `Validate()` is tested with missing FUNK_DB_PASSWORD (returns error)
- **AND** `Validate()` is tested with missing FUNK_DB_NAME (returns error)

#### Scenario: Configuration helper function tests

- **WHEN** configuration helper function tests are run
- **THEN** `getEnvOrDefault()` is tested with value present and missing
- **AND** `getEnvAsIntOrDefault()` is tested with valid, invalid, and missing values
- **AND** `getEnvAsDurationOrDefault()` is tested with valid, invalid, and missing values

### Requirement: Database Connection Unit Tests

The application SHALL have unit tests for database connection management using mocks.

#### Scenario: Connection pool creation tests

- **WHEN** database connection tests are run
- **THEN** `New()` is tested with valid configuration (mocked successful connection)
- **AND** `New()` is tested with connection retry logic (mocked failures with eventual success)
- **AND** `New()` is tested to return error after max retries (mocked persistent failures)
- **AND** `New()` is tested with invalid connection string (returns error)

#### Scenario: Connection and schema initialization tests

- **WHEN** connection and schema initialization tests are run
- **THEN** `ConnectAndInitializeSchema()` is tested with successful connection and schema init (mocked)
- **AND** `ConnectAndInitializeSchema()` is tested with connection failure (returns connection error)
- **AND** `ConnectAndInitializeSchema()` is tested with schema initialization failure (returns schema error)
- **AND** `ConnectAndInitializeSchema()` closes connection pool on schema initialization failure

#### Scenario: Connection health check tests

- **WHEN** connection health check tests are run
- **THEN** `Ping()` is tested with active connection (mocked, succeeds)
- **AND** `Ping()` is tested with failed connection (mocked, returns error)

#### Scenario: Connection cleanup tests

- **WHEN** connection cleanup tests are run
- **THEN** `Close()` is tested to properly close connection pool (mocked)
- **AND** `Close()` is tested to handle nil pool gracefully (no panic)

### Requirement: Database Schema Unit Tests

The application SHALL have unit tests for database schema initialization using mocks.

#### Scenario: Schema table creation tests

- **WHEN** schema initialization tests are run
- **THEN** `InitializeSchema()` is tested to create function table (mocked)
- **AND** `InitializeSchema()` is tested to create environment table (mocked)
- **AND** `InitializeSchema()` is tested to create all required indexes (mocked)

#### Scenario: Schema idempotency tests

- **WHEN** schema idempotency tests are run
- **THEN** `InitializeSchema()` is tested to be idempotent (can run multiple times without error)

#### Scenario: Schema error handling tests

- **WHEN** schema error handling tests are run
- **THEN** `InitializeSchema()` is tested to return error on table creation failure (mocked)
- **AND** `InitializeSchema()` is tested to return error on index creation failure (mocked)

### Requirement: Unit Test Isolation

Unit tests SHALL be isolated from external dependencies and integration test infrastructure.

#### Scenario: No integration test dependencies

- **WHEN** unit tests are examined
- **THEN** unit tests do not require real database connections
- **AND** unit tests do not include database setup/teardown logic
- **AND** unit tests use mocks for database dependencies
- **AND** unit tests can run without docker-compose or external services

#### Scenario: Mock usage

- **WHEN** database-related unit tests are examined
- **THEN** database operations are mocked using pgxmock or similar
- **AND** connection pool creation is mocked
- **AND** SQL execution is mocked
- **AND** no actual database queries are executed
