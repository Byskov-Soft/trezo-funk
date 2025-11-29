# Change: Add E2E Tests

## Why

The application currently has unit and integration tests that use mocks and isolated HTTP testing, but lacks end-to-end tests that verify the full system works together (database + server). E2E tests are essential for validating that the complete request flow works correctly, from HTTP request through database operations to HTTP response. The `docker-compose-test.yml` already includes a test server service, but it's not being used by the current test infrastructure.

## What Changes

- Add `bin/test-e2e.sh` script that orchestrates full stack testing (database + server)
- Create e2e test directory structure at `e2e-tests/`
- Add e2e test for deploy endpoint that makes real HTTP requests to running server
- Script starts all services from `docker-compose-test.yml` (database + builder + server)
- Script waits for server healthcheck before running tests
- Script cleans up containers and volumes after test completion
- E2E tests make HTTP requests to `http://localhost:8081` (test server port)

## Impact

- Affected specs: `testing` (new e2e testing requirement)
- Affected code:
  - `bin/test-e2e.sh` (new script)
  - `e2e-tests/` (new test files)
  - `Taskfile.yml` (optional: add e2e test task)
