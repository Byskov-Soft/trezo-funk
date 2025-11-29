# Testing Guide

This document explains the testing approach used in the trezo-funk project.

## Overview

The project uses a pragmatic testing approach with tests ranging from isolated unit tests to full end-to-end tests:

1. **Component Tests** - Tests that may use real components (like databases) or mocks, depending on what's being tested
2. **End-to-End Tests** - Full system tests with HTTP requests to a running server

Most tests are **hybrid** - they mock some dependencies while using real implementations for others. The mocking strategy comment at the top of each test file tells you what's real and what's mocked.

## Running Tests

All tests are executed using shell scripts that manage the test environment lifecycle:

### Component Tests

```bash
./bin/test.sh
# Or: task test
```

This script starts a PostgreSQL test database, runs all Go tests (excluding E2E), and tears down the environment.

### End-to-End Tests

```bash
./bin/test-e2e.sh
# Or: task test:e2e
```

This script starts the full stack (database + server), builds test binaries, runs E2E tests, and tears down the environment.

## Test Environment

The test scripts automatically configure the environment:

- **Database**: PostgreSQL on port 5555 (non-standard to avoid conflicts)
- **Server** (E2E only): HTTP server on port 8081
- **Credentials**: `test_user` / `test_password` / `test_db`
- **Configuration**: `docker-compose-test.yml`

## Mocking Strategy

Each test file includes a comment at the top describing its mocking strategy. This is important because **most tests are hybrid** - they use real implementations for some components and mocks for others.

### Why Hybrid Tests?

Tests exist on a spectrum:

- Database tests use real PostgreSQL to validate actual SQL execution
- Service tests mock the database but use real business logic
- Handler tests mock services but use real HTTP request/response processing
- E2E tests use real implementations for everything

The mocking strategy comment tells you exactly what's real and what's mocked in each test file.

### Example Mocking Strategy Comments

```go
// Mocking strategy:
// - Database: Real (using actual PostgreSQL connection via test.sh)
```

```go
// Mocking strategy:
// - HTTP requests: Synthetic (using httptest for multipart form handling)
// - Database: Mocked (using mockFunctionUpserter interface)
// - File operations: Real (multipart form file handling)
```

```go
// E2E tests for funk execution endpoint
// These tests make real HTTP requests to a running server instance
// and verify the complete flow from HTTP request through function execution to HTTP response
```

## Component Tests

Component tests validate individual parts of the system. Check the mocking strategy comment in each test file to understand what's real vs. mocked.

### Database Layer Tests

Location: `internal/database/*_test.go`

Most database tests use real PostgreSQL connections to validate SQL execution, transactions, error handling, and data integrity.

### Service Layer Tests

Location: `internal/server/service/**/​*_test.go`

Service tests typically mock database interfaces to test business logic in isolation. Available interfaces:

- `FunctionUpserter` - For upserting functions
- `FunctionMetadataGetter` - For retrieving metadata
- `FunctionBinaryGetter` - For retrieving binaries
- `FunctionEnvVarsGetter` - For retrieving environment variables
- `FunctionRepository` - Combines all getter interfaces
- `FunctionDeleter` - For deleting functions

### API Handler Tests

Location: `internal/server/api/*_test.go`

Handler tests typically mock services and use `httptest` for HTTP request/response handling.

## End-to-End Tests

Location: `e2e-tests/*_test.go`

E2E tests make real HTTP requests to a running server instance and validate complete workflows (deploy → execute → delete). They verify HTTP status codes, headers, response bodies, and end-to-end behavior.

## Writing Tests

### Test Data Isolation

Tests using real databases should:

- Use unique test data (e.g., timestamps in names)
- Clean up test data in defer statements
- Start with fresh schema (managed by `test.sh`)

### Best Practices

1. **Use descriptive test names**: `TestUpsertFunction_InsertNewFunction` not `TestUpsertFunction1`
2. **Test success and failure cases**: Cover both happy path and error scenarios
3. **Document mocking strategy**: Always include mocking strategy comment at top of test files
4. **Clean up resources**: Use defer to close connections and delete test data
5. **Use table-driven tests**: For multiple similar scenarios

## Test Organization

```
trezo-funk/
├── bin/
│   ├── test.sh              # Component test orchestration
│   └── test-e2e.sh          # E2E test orchestration
├── e2e-tests/
│   ├── deploy_test.go
│   ├── funk_test.go
│   ├── ...
│   └── testdata/
├── internal/
│   ├── config/config_test.go
│   ├── database/
│   │   ├── database_test.go
│   │   ├── query_test.go
│   │   └── ...
│   └── server/
│       ├── api/*_test.go
│       └── service/**/*_test.go
└── docker-compose-test.yml
```

All test files follow the `*_test.go` naming convention and should include a mocking strategy comment at the top.

## Troubleshooting

### Tests Fail to Connect to Database

- Ensure Docker is running
- Check port 5555 is available: `lsof -i :5555`
- Increase `MAX_WAIT` timeout in test scripts
- Check logs: `docker-compose -f docker-compose-test.yml logs`

### E2E Tests Fail with "Server Not Ready"

- Check server logs: `docker-compose -f docker-compose-test.yml logs trezo-funk-test-server`
- Check builder logs: `docker-compose -f docker-compose-test.yml logs trezo-funk-test-builder`
- Check port 8081 is available: `lsof -i :8081`

### Test Data Not Cleaned Up

- Ensure defer cleanup statements are present
- Manually clean up: `docker-compose -f docker-compose-test.yml down -v`

### Tests Pass Individually But Fail Together

- Use unique test data names (timestamps)
- Verify cleanup defer statements execute
- Check for shared state or race conditions
- Use `t.Parallel()` cautiously with database tests

## Continuous Integration

For CI/CD pipelines:

```bash
./bin/test.sh        # Run component tests
./bin/test-e2e.sh    # Run E2E tests
```

Both scripts handle environment setup, execution, and teardown automatically.

## Summary

The trezo-funk project uses a pragmatic testing approach:

1. **Component Tests** (`./bin/test.sh`)

   - Hybrid approach: mock what makes sense for each test
   - Each test file documents its mocking strategy
   - Most use real database connections

2. **E2E Tests** (`./bin/test-e2e.sh`)
   - Everything is real: server, database, HTTP
   - Test complete workflows end-to-end

**Key insight**: Tests exist on a spectrum. Rather than strict "unit" vs "integration" categories, we have hybrid tests that mock what makes sense for that specific test. The mocking strategy comment in each test file tells you exactly what's real and what's mocked.
