# Change: Refactor DB Pool Interface

## Why

Currently, the `DB` struct uses a concrete `*pgxpool.Pool` type, which prevents testing actual `DB` methods (like `UpsertFunction()`, `GetFunctionMetadata()`, etc.) with mocks. The existing tests use "SQL pattern testing" which tests SQL queries directly but doesn't test the actual method implementations, error handling, or transaction logic within those methods. By refactoring `DB` to use a pool interface, we can enable unit testing of actual DB methods with mocks, providing better test coverage and confidence.

## What Changes

- Add `DBPool` interface to `internal/database/` package that abstracts pool operations:
  - `Begin(ctx context.Context) (pgx.Tx, error)`
  - `QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row`
  - `Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error)`
  - `Exec(ctx context.Context, sql string, args ...interface{}) (pgconn.CommandTag, error)`
  - `Ping(ctx context.Context) error`
  - `Close()`
- Refactor `DB` struct in `internal/database/database.go`:
  - Change `Pool *pgxpool.Pool` field to `Pool DBPool` interface
  - Update `New()` constructor to accept and wrap `*pgxpool.Pool` (which implements the interface)
  - Ensure backward compatibility (existing code continues to work)
- Update database query methods in `internal/database/query.go`:
  - Methods continue to work through interface (no logic changes)
- Add new tests in `internal/database/query_test.go`:
  - Test actual `DB.UpsertFunction()` method with mocks
  - Test actual `DB.GetFunctionMetadata()` method with mocks
  - Test actual `DB.GetFunctionBinary()` method with mocks
  - Test actual `DB.GetFunctionEnvVars()` method with mocks
  - Test error handling and transaction rollback in actual methods
- Keep existing SQL pattern tests (they remain valid and complementary)

## Impact

- Affected specs: `golang-application` (MODIFIED - Database Connection requirement), `testing` (MODIFIED - Database Query Layer Unit Tests requirement)
- Affected code:
  - `internal/database/database.go` (use interface for Pool)
  - `internal/database/query.go` (no changes, works through interface)
  - `internal/database/query_test.go` (add method-level tests)
- Testing: Enables unit testing of actual DB methods with mocks, complementing existing SQL pattern tests
