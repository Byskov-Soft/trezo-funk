# Change: Refactor Service Database Interfaces

## Why

The `DeploymentService` and `FunctionRunner` services currently depend on the concrete `*database.DB` type, which makes unit testing difficult. The project's testing documentation (`docs/testing/db-unit-testing.md`) acknowledges this limitation and recommends using interfaces for better testability. Currently, testing these services requires either integration tests with real databases or complex workarounds. By introducing interfaces for database operations, we can enable proper unit testing with mocks while maintaining backward compatibility.

## What Changes

- Add database operation interfaces to `internal/database/` package:
  - `FunctionUpserter` interface for `UpsertFunction()` operations
  - `FunctionMetadataGetter` interface for `GetFunctionMetadata()` operations
  - `FunctionBinaryGetter` interface for `GetFunctionBinary()` operations
  - `FunctionEnvVarsGetter` interface for `GetFunctionEnvVars()` operations
  - Combined `FunctionRepository` interface that includes all operations
- Refactor `DeploymentService` in `internal/server/service/deployer/deployer.go`:
  - Change `db *database.DB` field to use `FunctionUpserter` interface
  - Update constructor to accept interface instead of concrete type
- Refactor `FunctionRunner` in `internal/server/service/runner/runner.go`:
  - Change `db *database.DB` field to use `FunctionRepository` interface
  - Update constructor to accept interface instead of concrete type
- Update API handlers in `internal/server/api/` to pass concrete `*database.DB` instances (which implement the interfaces)
- Ensure `*database.DB` implements all new interfaces (backward compatible)
- **Existing database tests remain unchanged**: Current SQL pattern tests in `internal/database/query_test.go` continue to work as-is (they test SQL patterns, not DB methods directly)
- **Optional improvement**: Add helper functions to enable testing actual `DB` methods through interfaces in future (does not require changes to existing tests)

## Impact

- Affected specs: `golang-application` (MODIFIED - Service Testability requirement), `testing` (MODIFIED - Unit Test Isolation requirement)
- Affected code:
  - `internal/database/query.go` (add interfaces)
  - `internal/server/service/deployer/deployer.go` (use interface)
  - `internal/server/service/runner/runner.go` (use interface)
  - `internal/server/api/deploy.go` (no changes needed, DB implements interface)
  - `internal/server/api/funk.go` (no changes needed, DB implements interface)
- Testing: Enables unit testing of services with mocks without requiring real database connections
