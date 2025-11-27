## 1. Add Database Interfaces

- [x] 1.1 Add `FunctionUpserter` interface to `internal/database/query.go` with `UpsertFunction()` method signature
- [x] 1.2 Add `FunctionMetadataGetter` interface to `internal/database/query.go` with `GetFunctionMetadata()` method signature
- [x] 1.3 Add `FunctionBinaryGetter` interface to `internal/database/query.go` with `GetFunctionBinary()` method signature
- [x] 1.4 Add `FunctionEnvVarsGetter` interface to `internal/database/query.go` with `GetFunctionEnvVars()` method signature
- [x] 1.5 Add `FunctionRepository` interface to `internal/database/query.go` that embeds all getter interfaces
- [x] 1.6 Verify `*database.DB` implements all interfaces (compile check)

## 2. Refactor DeploymentService

- [x] 2.1 Update `DeploymentService` struct in `internal/server/service/deployer/deployer.go` to use `FunctionUpserter` interface instead of `*database.DB`
- [x] 2.2 Update `New()` constructor to accept `FunctionUpserter` interface parameter
- [x] 2.3 Verify `Deploy()` method continues to work with interface (no logic changes)
- [x] 2.4 Update `internal/server/api/deploy.go` to verify it still compiles (DB implements interface automatically)

## 3. Refactor FunctionRunner

- [x] 3.1 Update `FunctionRunner` struct in `internal/server/service/runner/runner.go` to use `FunctionRepository` interface instead of `*database.DB`
- [x] 3.2 Update `NewFunctionRunner()` constructor to accept `FunctionRepository` interface parameter
- [x] 3.3 Verify `Run()`, `cacheBinary()`, and `executeFunction()` methods continue to work with interface (no logic changes)
- [x] 3.4 Update `internal/server/api/funk.go` to verify it still compiles (DB implements interface automatically)

## 4. Validation and Testing

- [x] 4.1 Run `go build ./...` to verify all code compiles
- [x] 4.2 Run existing database tests (`go test ./internal/database/...`) to ensure no regressions
- [x] 4.3 Verify existing SQL pattern tests continue to work (they test SQL directly, not DB methods)
- [x] 4.4 Create example unit test demonstrating interface-based mocking for `DeploymentService`
- [x] 4.5 Create example unit test demonstrating interface-based mocking for `FunctionRunner`
- [x] 4.6 Verify integration tests still pass (real DB instances work with interfaces)

## 5. Documentation

- [x] 5.1 Update `docs/testing/db-unit-testing.md` to:
  - Document new interfaces and their purpose
  - Show examples of service layer testing with interface mocks
  - Clarify relationship between SQL pattern tests (existing) and interface-based tests (new)
  - Update "Alternative Approaches" section to reflect interfaces are now implemented
- [x] 5.2 Add comments to interfaces in `internal/database/query.go` explaining their purpose
- [x] 5.3 Verify `TESTING.md` reflects new testing capabilities for service layer
