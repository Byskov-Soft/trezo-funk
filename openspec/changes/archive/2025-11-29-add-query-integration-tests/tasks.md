# Tasks: Integration Tests for Database Query Operations

## 1. Test Implementation

- [x] 1.1 Create `internal/database/query_integration_test.go` with build tag `//go:build integration`
- [x] 1.2 Add integration tests for `UpsertFunction()` - insert new function with environment variables
- [x] 1.3 Add integration tests for `UpsertFunction()` - update existing function
- [x] 1.4 Add integration tests for `UpsertFunction()` - transaction rollback on error
- [x] 1.5 Add integration tests for `UpsertFunction()` - empty environment variables
- [x] 1.6 Add integration tests for `GetFunctionMetadata()` - existing function
- [x] 1.7 Add integration tests for `GetFunctionMetadata()` - non-existent function
- [x] 1.8 Add integration tests for `GetFunctionBinary()` - existing function
- [x] 1.9 Add integration tests for `GetFunctionBinary()` - non-existent function
- [x] 1.10 Add integration tests for `GetFunctionEnvVars()` - with multiple variables
- [x] 1.11 Add integration tests for `GetFunctionEnvVars()` - empty result
- [x] 1.12 Add integration tests validating foreign key constraints (CASCADE delete)

## 2. Test Data Management

- [x] 2.1 Ensure tests use transactions for data isolation
- [x] 2.2 Verify test cleanup (rollback or explicit deletion)
- [x] 2.3 Test data consistency across related tables (function + environment)

## 3. Validation

- [x] 3.1 Run integration tests using `task test:integration` and verify all pass
- [x] 3.2 Ensure tests are independent and can run in any order
- [x] 3.3 Verify tests properly clean up database state

## 4. Specification

- [x] 4.1 Update specs in `openspec/changes/add-query-integration-tests/specs/testing/spec.md`
- [x] 4.2 Run `openspec validate add-query-integration-tests --strict` and resolve all issues
