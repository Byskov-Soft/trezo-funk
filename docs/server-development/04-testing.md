# Server Testing

We use a hybrid testing approach, combining unit, integration, and end-to-end tests.

## Test Categories

1.  **Unit Tests** (`TestUnit*`): Isolated tests for individual components. May use mocks.
2.  **Integration Tests** (`TestInt*`): Tests interacting with real dependencies (uses `docker-compose-test.yml` for DB).
3.  **End-to-End Tests** (`e2e-tests/`): Full system tests running against a complete environment.

## Running Tests

Use `Task` or the provided shell scripts in `bin/`.

| Command | Description |
|---------|-------------|
| `task test` | Run unit, integration and e2e tests |
| `task test:unit` | Run only unit tests |
| `task test:integration` | Run only integration tests (requires DB) |
| `task test:e2e` | Run end-to-end tests (requires full stack) |

## Test Environment

Both Integration and End-to-End tests use `docker-compose-test.yml` to manage dependencies.

- **Integration Tests**: Starts only the PostgreSQL database container.
- **E2E Tests**: Starts the full stack (Database + App).

## E2E Testing

End-to-end tests run against the full environment.

- **Script**: `bin/test-e2e.sh`
- **Usage**:
  ```bash
  ./bin/test-e2e.sh [TestName] [-a]
  ```
  - `-a`: Auto-grep failures for easier debugging.

## Mocking

Tests often use a hybrid approach. Check the comments at the top of test files to understand the mocking strategy for that specific file.
