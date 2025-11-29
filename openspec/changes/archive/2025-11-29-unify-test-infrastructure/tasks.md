## 1. Remove Database Unit Tests

- [x] 1.1 Delete `internal/database/database_test.go` (unit tests with mocks)
- [x] 1.2 Delete `internal/database/query_test.go` (unit tests with mocks)
- [x] 1.3 Delete `internal/database/schema_test.go` (unit tests with mocks)

## 2. Rename Integration Test Files

- [x] 2.1 Rename `internal/database/database_integration_test.go` → `internal/database/database_test.go`
- [x] 2.2 Rename `internal/database/schema_integration_test.go` → `internal/database/schema_test.go`
- [x] 2.3 Rename `internal/database/query_integration_test.go` → `internal/database/query_test.go`
- [x] 2.4 Remove `//go:build integration` build tags from renamed files

## 3. Add Mocking Documentation Comments

- [x] 3.1 Add mocking strategy comment to `internal/database/database_test.go` (document real database usage)
- [x] 3.2 Add mocking strategy comment to `internal/database/schema_test.go` (document real database usage)
- [x] 3.3 Add mocking strategy comment to `internal/database/query_test.go` (document real database usage)
- [x] 3.4 Add mocking strategy comment to `internal/server/api/health_test.go` (document mocked database, real HTTP via httptest)
- [x] 3.5 Add mocking strategy comment to `internal/server/api/deploy_test.go` (document mocked database, real HTTP via httptest)
- [x] 3.6 Add mocking strategy comment to `internal/server/api/funk_test.go` (document mocked database, real HTTP via httptest)
- [x] 3.7 Add mocking strategy comment to `internal/server/api/test_test.go` (document real file operations)
- [x] 3.8 Add mocking strategy comment to `internal/server/service/runner/runner_test.go` (document mocked database, real file operations)
- [x] 3.9 Add mocking strategy comment to `internal/server/service/deployer/deployer_test.go` (if it exists, document mocked database)
- [x] 3.10 Add mocking strategy comment to `internal/database/query_test.go` (if it has unit tests, document mocked database)
- [x] 3.11 Add mocking strategy comment to `internal/database/schema_test.go` (if it has unit tests, document mocked database)
- [x] 3.12 Add mocking strategy comment to `internal/config/config_test.go` (document no mocking needed)

## 4. Update Taskfile

- [x] 4.1 Update `Taskfile.yml` to remove `test:integration` task
- [x] 4.2 Update `test` task in `Taskfile.yml` to run `./bin/test-integration.sh`

## 5. Validation

- [x] 5.1 Run `./bin/test-integration.sh` to verify all tests pass
- [x] 5.2 Verify no references to `_integration_test.go` files remain
- [x] 5.3 Verify all test files have mocking documentation comments
