## MODIFIED Requirements

### Requirement: Unit Test Isolation

Unit tests SHALL be isolated from external dependencies and integration test infrastructure.

#### Scenario: No integration test dependencies

- **WHEN** unit tests are examined
- **THEN** unit tests do not require real database connections
- **AND** unit tests do not include database setup/teardown logic
- **AND** unit tests use mocks for database dependencies
- **AND** unit tests can run without docker-compose or external services
- **AND** service layer unit tests use database interfaces for dependency injection

#### Scenario: Mock usage

- **WHEN** database-related unit tests are examined
- **THEN** database operations are mocked using pgxmock or similar
- **AND** connection pool creation is mocked
- **AND** SQL execution is mocked
- **AND** no actual database queries are executed
- **AND** service layer tests use mock implementations of database interfaces (`FunctionUpserter`, `FunctionRepository`)

#### Scenario: Service layer unit testing

- **WHEN** service layer unit tests are examined
- **THEN** `DeploymentService` tests use mock `FunctionUpserter` implementations
- **AND** `FunctionRunner` tests use mock `FunctionRepository` implementations
- **AND** service tests do not require real database connections
- **AND** service tests can verify business logic independently of database implementation


