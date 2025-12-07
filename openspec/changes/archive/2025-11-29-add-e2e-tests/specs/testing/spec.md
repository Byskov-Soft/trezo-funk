## ADDED Requirements

### Requirement: End-to-End Test Infrastructure

The system SHALL provide end-to-end testing infrastructure that validates the complete system (database + server) by making real HTTP requests to a running server instance.

#### Scenario: E2E test orchestration script

- **WHEN** e2e tests are executed
- **THEN** script `bin/test-e2e.sh` starts all services from `docker-compose-test.yml` (database, builder, server)
- **AND** script waits for database healthcheck to pass
- **AND** script waits for server to be ready (checks `/health` endpoint)
- **AND** script sets environment variables for tests (FUNK_DB_HOST, FUNK_DB_PORT, FUNK_DB_USER, FUNK_DB_PASSWORD, FUNK_DB_NAME)
- **AND** script runs e2e tests with `go test` command
- **AND** script cleans up containers and volumes on exit (handles EXIT, INT, TERM signals)

#### Scenario: E2E test environment setup

- **WHEN** e2e test script starts
- **THEN** test database service (`trezo-funk-postgres-test`) is started
- **AND** test builder service (`trezo-funk-test-builder`) builds server binary
- **AND** test server service (`trezo-funk-test-server`) runs on port 8081
- **AND** all services are connected via test network
- **AND** server connects to test database using environment variables

#### Scenario: E2E test file organization

- **WHEN** e2e test files are examined
- **THEN** e2e tests are located in `e2e-tests/` directory at project root
- **AND** test files follow Go conventions (`*_test.go` suffix)
- **AND** test functions use `TestXxx` naming pattern
- **AND** tests make real HTTP requests to `http://localhost:8081`
- **AND** tests use real database connections for verification

### Requirement: Deploy Endpoint E2E Test

The system SHALL provide an end-to-end test for the deploy endpoint that validates the complete request flow from HTTP request through database storage to HTTP response.

#### Scenario: Deploy new function e2e test

- **WHEN** e2e test for deploy endpoint is executed
- **THEN** test makes real HTTP POST request to `http://localhost:8081/api/deploy`
- **AND** test creates multipart form with function name, description, binary file, and environment variables
- **AND** test verifies response status is 201 Created
- **AND** test verifies response Content-Type is application/json
- **AND** test verifies response JSON contains function metadata (id, name, description, created_at, updated_at, is_update=false)
- **AND** test queries database directly to verify function is stored with correct name and description
- **AND** test queries database to verify binary data is stored correctly
- **AND** test queries database to verify environment variables are stored correctly

#### Scenario: Deploy update function e2e test

- **WHEN** e2e test deploys function with same name twice
- **THEN** first deployment returns 201 Created with is_update=false
- **AND** second deployment returns 200 OK with is_update=true
- **AND** test verifies updated_at timestamp changes on second deployment
- **AND** test verifies function binary is replaced in database
- **AND** test verifies environment variables are replaced (old vars removed, new vars added)

#### Scenario: E2E test cleanup

- **WHEN** e2e test script completes (success or failure)
- **THEN** script stops all containers with `docker-compose -f docker-compose-test.yml down`
- **AND** script removes test volume `trezo-funk_postgres_test_data`
- **AND** script ensures clean state for next test run
