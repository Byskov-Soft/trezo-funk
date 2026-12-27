# Server Testing

We use a hybrid testing approach, combining unit, integration, and API tests.

## Test Categories

1.  **Unit Tests** (`TestUnit*`): Isolated tests for individual components. May use mocks.
2.  **Integration Tests** (`TestInt*`): Tests interacting with real dependencies (uses `docker-compose-test.yml` for DB).
3.  **API Tests** (`api-tests/`): Full system tests running against a complete environment.

## Running Tests

Use `Task` or the provided shell scripts in `bin/`.

| Command | Description |
|---------|-------------|
| `task test` | Run unit, integration and API tests |
| `task test:unit` | Run only unit tests |
| `task test:integration` | Run only integration tests (requires DB) |
| `task test:api` | Run API tests (requires full stack) |

## Test Environment

Both Integration and API tests use `docker-compose-test.yml` to manage dependencies.

- **Integration Tests**: Starts only the PostgreSQL database container.
- **API Tests**: Starts the full stack (Database + App).

## API Testing

API tests run against the full environment.

- **Script**: `bin/test-api.sh`
- **Usage**:
  ```bash
  ./bin/test-api.sh [TestName] [-a]
  ```
  - `-a`: Auto-grep failures for easier debugging.

## Mocking

Tests often use a hybrid approach. Check the comments at the top of test files to understand the mocking strategy for that specific file.
