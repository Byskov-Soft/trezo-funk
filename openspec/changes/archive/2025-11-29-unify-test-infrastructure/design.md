# Design: Unify Test Infrastructure

## Context

The current test infrastructure has two parallel test systems:

1. Unit tests that mock database operations using `pgxmock`
2. Integration tests that use real PostgreSQL connections via `docker-compose-test.yml`

The database unit tests (`database_test.go`) were found to provide minimal value:

- They test third-party library behavior (`pgxpool.ParseConfig`) rather than our code
- They test isolated logic (retry delay calculations) without exercising actual retry mechanisms
- They test error formatting without verifying error generation
- Integration tests already comprehensively cover real database behavior

## Goals

1. Simplify test infrastructure by removing redundant unit tests
2. Make test execution consistent - all tests run against real database
3. Document mocking strategy clearly in test files
4. Reduce confusion about which tests to run

## Non-Goals

- Changing mocking strategy for API/service layer tests (they will continue to mock database)
- Changing file operation testing (will continue to use real file system)
- Changing HTTP testing approach (will continue to use `httptest`)

## Decisions

### Decision: Remove Database Unit Tests

**Rationale**: Database unit tests (`database_test.go`, `query_test.go`, `schema_test.go`) test third-party library behavior and isolated logic rather than actual functionality. Integration tests provide comprehensive coverage of real database behavior including connection management, retry logic, error handling, and query execution.

**Alternatives considered**:

- Keep both unit and integration tests: Rejected - creates redundancy and maintenance burden
- Refactor unit tests to be more valuable: Rejected - would require significant refactoring of `New()` to inject dependencies, which adds complexity without clear benefit

### Decision: Unify Test Execution

**Rationale**: All tests will run via `test-integration.sh`, which ensures consistent test environment and eliminates confusion about which tests to run. This simplifies the developer experience.

**Alternatives considered**:

- Keep separate test commands: Rejected - creates confusion and maintenance overhead
- Make integration tests optional: Rejected - if we're removing unit tests, integration tests become the primary test suite

### Decision: Document Mocking Strategy in Test Files

**Rationale**: Clear documentation at the top of test files helps developers understand what dependencies are real vs mocked, making tests easier to understand and maintain.

**Standard comment format**:

```go
// Mocking strategy:
// - HTTP requests: Real (using httptest for isolated HTTP testing)
// - Database: Mocked (using pgxmock)
// - File operations: Real (actual file system)
```

**Exception**: Database package tests (`internal/database/*_test.go`) will use real database connections (no mocking).

## Risks / Trade-offs

### Risk: Slower Test Execution

**Mitigation**: Integration tests already require database setup, so this doesn't change execution time. The removed unit tests were fast but provided minimal value.

### Risk: Tests Require Database

**Mitigation**: This is already the case for integration tests. Developers can use `test-integration.sh` which handles database setup/teardown automatically.

### Risk: Loss of Fast Feedback for Database Logic

**Mitigation**: Integration tests provide better feedback by testing real behavior. The removed unit tests didn't actually test real behavior effectively.

## Migration Plan

1. Remove `internal/database/database_test.go`
2. Rename integration test files (remove `_integration` suffix)
3. Add mocking documentation comments to all test files
4. Update `Taskfile.yml` to have single `test` task
5. Update test execution documentation

## Open Questions

None - the approach is straightforward and well-defined.
