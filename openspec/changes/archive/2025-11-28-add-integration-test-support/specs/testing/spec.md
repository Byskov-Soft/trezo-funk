## ADDED Requirements

### Requirement: Integration Test Infrastructure

The system SHALL provide integration testing infrastructure for testing database code against a real PostgreSQL instance.

#### Scenario: Running integration tests for database code

- **WHEN** developer runs integration test command
- **THEN** system starts PostgreSQL using `docker-compose-test.yml`
- **AND** system waits for database healthcheck to pass
- **AND** system creates fresh database schema for tests
- **AND** system runs Go integration tests against real database
- **AND** system tears down test environment after completion

#### Scenario: Database setup and teardown

- **WHEN** integration tests start
- **THEN** system creates clean database schema using `InitializeSchema()`
- **AND** system ensures test data isolation between test runs
- **WHEN** integration tests complete
- **THEN** orchestration script stops containers with `docker-compose -f docker-compose-test.yml down`
- **AND** orchestration script removes volumes with `docker volume rm trezo-funk_postgres_test_data`

### Requirement: Integration Test Orchestration

The system SHALL provide orchestration scripts for managing test environment lifecycle using Docker commands.

#### Scenario: Test environment management

- **WHEN** integration test script starts
- **THEN** script in `/bin/test-integration.sh` starts test environment
- **AND** script handles container startup with healthcheck validation
- **AND** script provides cleanup on exit (trap signals)
- **WHEN** integration test script finishes
- **THEN** script removes containers and volumes to ensure clean state

### Requirement: Integration Test File Organization

The system SHALL organize integration test files following Go conventions with build tags for separation.

#### Scenario: Test file structure

- **WHEN** integration tests are organized
- **THEN** integration tests use `//go:build integration` build tag
- **AND** test files are placed alongside source files with `_integration_test.go` suffix
- **AND** test data files are placed in `testdata/` directories within packages
- **AND** setup files for database operations are in `testdata/` with `.sql` extension

#### Scenario: Test data management

- **WHEN** integration tests require test data
- **THEN** test data files are stored in `testdata/` directories
- **AND** database schema files use `.sql` extension in `testdata/`
- **AND** test data is isolated between test runs using transactions or cleanup

#### Scenario: Integration test orchestration

- **WHEN** integration tests are executed
- **THEN** orchestration scripts are located in `/bin/` directory
- **AND** Taskfile provides command to trigger integration test runner
- **AND** test environment is isolated from development database

### Requirement: Integration Test Extensibility

The integration test infrastructure SHALL support extending tests to new modules without major changes.

#### Scenario: Adding integration tests for new modules

- **WHEN** new module requires integration testing
- **THEN** integration test runner supports running tests for other modules
- **AND** orchestration logic remains unchanged
- **AND** documentation guides contributors on adding new integration tests

### Requirement: Integration Test Documentation

The integration test workflow SHALL be documented for contributors.

#### Scenario: Understanding integration test setup

- **WHEN** contributor needs to run integration tests
- **THEN** documentation explains test environment setup
- **AND** documentation explains database create/teardown requirements
- **AND** documentation provides examples for adding new integration tests

### Requirement: Initial Integration Test Scope

The initial implementation SHALL focus on integration testing for the database connection and schema initialization layer.

#### Scenario: Database connection integration tests

- **WHEN** initial integration tests are implemented
- **THEN** tests focus on `internal/database/database.go` connection functionality
- **AND** tests validate real PostgreSQL connection using `New()` function
- **AND** tests verify `ConnectAndInitializeSchema()` with real database
- **AND** tests validate `Ping()` healthcheck functionality
- **AND** tests ensure proper connection cleanup with `Close()`

#### Scenario: Database schema integration tests

- **WHEN** initial integration tests are implemented
- **THEN** tests focus on `internal/database/schema.go` schema functionality
- **AND** tests validate `InitializeSchema()` creates tables correctly
- **AND** tests verify schema idempotency (can run multiple times)
- **AND** tests confirm table creation matches expected structure
- **AND** tests use real database to verify SQL execution
