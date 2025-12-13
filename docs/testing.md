# Testing Guide

This document explains the testing approach used in the trezo-funk project.

## Overview

The project uses a pragmatic testing approach with tests ranging from isolated unit tests to full end-to-end tests:

- **Component Tests** - Tests that may use real components (like databases) or mocks, depending on what's being tested
- **End-to-End Tests** - Full system tests using a test database

Most tests are **hybrid** - they mock some dependencies while using real implementations for others. The mocking strategy comment at the top of each test file tells you what's real and what's mocked.

## Running Tests

All tests are executed using shell scripts that manage the test environment lifecycle:

### All Tests (Unit + Integration)

```bash
task test
```

This runs both unit and integration tests in sequence.

### Unit Tests

```bash
task test:unit
```

- Runs tests prefixed with `TestUnit*`

### Integration Tests

```bash
task test:integration
```

- Runs tests prefixed with `TestInt*`
- Runs against a database provided by `docker-compose-test.yml`

### End-to-End Tests

```bash
task test:e2e
```

- Runs against a database provided by `docker-compose-test.yml`

You can use the `bin/test-e2e.sh` script directly (called by `task test:e2e`). It supports an `-a` flag (auto failure grepping). This will print out all test failures (greps `FAIL:`) after the regular output.

```bash
./bin/test-e2e.sh TestName    # Run specific test
./bin/test-e2e.sh -a          # Run all tests with auto failure grepping
./bin/test-e2e.sh -a TestName # Run specific test with auto failure grepping
```

### Test Name Validation

```bash
task test:validate
```

- Ensures all tests (excluding e2e) are properly prefixed with `TestUnit` or `TestInt`.
