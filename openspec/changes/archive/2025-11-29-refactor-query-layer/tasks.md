# Implementation Tasks

## 1. Create Query Package Structure

- [x] 1.1 Create `internal/database/query/` directory
- [x] 1.2 Create `types.go` with FunctionResult and FunctionMetadata types
- [x] 1.3 Create `interfaces.go` with all interface definitions
- [x] 1.4 Create `query-upsert.go` with UpsertFunction implementation
- [x] 1.5 Create `query-metadata.go` with GetFunctionMetadata implementation
- [x] 1.6 Create `query-binary.go` with GetFunctionBinary implementation
- [x] 1.7 Create `query-envvars.go` with GetFunctionEnvVars implementation
- [x] 1.8 Create `query-delete.go` with DeleteFunction implementation

## 2. Move and Update Tests

- [x] 2.1 Move `query_test.go` to `internal/database/query/query_test.go`
- [x] 2.2 Update package declaration in test file to `query`
- [x] 2.3 Update test imports to reference parent `database` package for DB type
- [x] 2.4 Verify all integration tests still pass

## 3. Update Service Layer Imports

- [x] 3.1 Update `internal/server/service/deployer/deployer.go` imports
- [x] 3.2 Update `internal/server/service/deployer/deployer_test.go` imports
- [x] 3.3 Update `internal/server/service/runner/runner.go` imports
- [x] 3.4 Update `internal/server/service/runner/runner_test.go` imports
- [x] 3.5 Update `internal/server/service/deleter/deleter.go` imports
- [x] 3.6 Update `internal/server/service/deleter/deleter_test.go` imports

## 4. Update API Layer Imports

- [x] 4.1 Update `internal/server/api/deploy.go` imports
- [x] 4.2 Update `internal/server/api/deploy_test.go` imports
- [x] 4.3 Update `internal/server/api/funk.go` imports
- [x] 4.4 Update `internal/server/api/funk_test.go` imports
- [x] 4.5 Update `internal/server/api/delete.go` imports
- [x] 4.6 Update `internal/server/api/delete_test.go` imports
- [x] 4.7 Update `internal/server/api/health.go` imports
- [x] 4.8 Update `internal/server/api/health_test.go` imports

## 5. Update Server and Main Imports

- [x] 5.1 Update `internal/server/server.go` imports if needed
- [x] 5.2 Update `cmd/server/main.go` imports if needed

## 6. Cleanup and Verification

- [x] 6.1 Delete `internal/database/query.go`
- [x] 6.2 Delete `internal/database/query_test.go`
- [x] 6.3 Run all unit tests to verify no breakage
- [x] 6.4 Run all integration tests to verify no breakage
- [x] 6.5 Verify application builds successfully
- [x] 6.6 Run linter to check for any issues

