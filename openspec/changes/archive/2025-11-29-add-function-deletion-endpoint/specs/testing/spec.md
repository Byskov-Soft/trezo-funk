## ADDED Requirements

### Requirement: Deletion Handler Tests with Real Filesystem

The application SHALL provide unit tests for the deletion HTTP handler that use real filesystem operations while mocking database and HTTP layers.

#### Scenario: Test structure follows funk_test.go pattern

- **WHEN** deletion handler tests are implemented
- **THEN** tests use httptest for HTTP request/response testing
- **AND** tests use pgxmock for database mocking
- **AND** tests use real temporary files and directories for filesystem operations
- **AND** tests follow the same mocking strategy as funk_test.go

#### Scenario: Test successful deletion with real file cleanup

- **WHEN** testing successful function deletion
- **THEN** test creates real temporary binary and JSON files in test directory
- **AND** test mocks database to return function ID and successful deletion
- **AND** test verifies files are actually deleted from filesystem
- **AND** test uses t.TempDir() for automatic cleanup
- **AND** test returns 200 OK with empty body

#### Scenario: Test idempotent deletion behavior

- **WHEN** testing deletion of non-existent function
- **THEN** test mocks database to indicate function doesn't exist
- **AND** test verifies no filesystem operations are attempted
- **AND** test returns 200 OK with empty body
- **AND** test verifies idempotent behavior

#### Scenario: Test filesystem cleanup with multiple files

- **WHEN** testing deletion with multiple cached files
- **THEN** test creates multiple binary files matching pattern `/tmp/trezo-funk/<id>-*`
- **AND** test creates multiple JSON files matching pattern `/tmp/trezo-funk/<id>-*.json`
- **AND** test mocks database to return function ID
- **AND** test verifies all matching files are deleted
- **AND** test verifies files for other function IDs are not affected

#### Scenario: Test filesystem cleanup failure handling

- **WHEN** testing deletion with filesystem cleanup failure
- **THEN** test mocks database to succeed
- **AND** test simulates filesystem error (e.g., permission denied)
- **AND** test verifies 200 OK is still returned
- **AND** test verifies error is logged but doesn't fail request

#### Scenario: Test database error handling

- **WHEN** testing deletion with database error
- **THEN** test mocks database to return error
- **AND** test verifies 500 Internal Server Error is returned
- **AND** test verifies error response contains JSON error message
- **AND** test verifies no filesystem cleanup is attempted

#### Scenario: Test function name extraction from URL

- **WHEN** testing DELETE request to `/api/funk/<function-name>`
- **THEN** test uses chi.RouteContext to set URL parameter
- **AND** test verifies function name is correctly extracted
- **AND** test verifies empty function name returns 400 Bad Request

#### Scenario: Test Content-Type header

- **WHEN** testing error responses
- **THEN** test verifies Content-Type is application/json
- **AND** test verifies error response body is valid JSON
- **AND** test verifies error response contains error message field

### Requirement: Deletion Service Tests

The application SHALL provide unit tests for the deletion service that verify business logic with mocked database.

#### Scenario: Service unit tests with mocked database

- **WHEN** deletion service tests are implemented
- **THEN** tests mock FunctionDeleter interface
- **AND** tests verify service calls database with correct parameters
- **AND** tests verify service returns structured results
- **AND** tests verify error handling and propagation

#### Scenario: Filesystem cleanup logic tests

- **WHEN** testing filesystem cleanup in service
- **THEN** tests use real temporary files to verify cleanup logic
- **AND** tests verify glob pattern matching works correctly
- **AND** tests verify only files for specified function ID are deleted
- **AND** tests verify cleanup handles missing files gracefully

### Requirement: Database Deletion Tests

The application SHALL provide tests for the DeleteFunction database operation following existing test patterns.

#### Scenario: Unit tests with pgxmock

- **WHEN** DeleteFunction unit tests are implemented
- **THEN** tests use pgxmock to mock database queries
- **AND** tests verify correct SQL statements are executed
- **AND** tests verify function ID is returned
- **AND** tests verify error handling

#### Scenario: Integration tests with real database

- **WHEN** DeleteFunction integration tests are implemented
- **THEN** tests use real PostgreSQL database
- **AND** tests verify CASCADE delete of environment variables
- **AND** tests verify transactional behavior
- **AND** tests verify idempotent deletion (deleting non-existent function)
- **AND** tests follow patterns from query_test.go

