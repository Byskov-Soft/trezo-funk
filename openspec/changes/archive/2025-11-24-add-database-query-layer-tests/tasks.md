## 1. Implementation

- [x] 1.1 Create `internal/database/query_test.go` file
- [x] 1.2 Add test helper functions for creating mock database pools
- [x] 1.3 Implement tests for `UpsertFunction()`:
  - [x] 1.3.1 Test inserting new function successfully
  - [x] 1.3.2 Test updating existing function (same name)
  - [x] 1.3.3 Test handling environment variables correctly (insert and update)
  - [x] 1.3.4 Test transaction rollback on error
  - [x] 1.3.5 Test IsUpdate flag returns correctly (false for insert, true for update)
  - [x] 1.3.6 Test error cases (connection failures, query failures)
- [x] 1.4 Implement tests for `GetFunctionMetadata()`:
  - [x] 1.4.1 Test retrieving metadata for existing function
  - [x] 1.4.2 Test error for non-existent function
  - [x] 1.4.3 Test error handling for query failures
- [x] 1.5 Implement tests for `GetFunctionBinary()`:
  - [x] 1.5.1 Test retrieving binary data correctly
  - [x] 1.5.2 Test error for non-existent function
  - [x] 1.5.3 Test error handling for query failures
- [x] 1.6 Implement tests for `GetFunctionEnvVars()`:
  - [x] 1.6.1 Test retrieving all environment variables
  - [x] 1.6.2 Test returning empty map when no env vars exist
  - [x] 1.6.3 Test error handling for query failures
- [ ] 1.7 Implement concurrent access tests (if feasible with mocks)
- [x] 1.8 Verify all tests pass with `go test ./internal/database -v`
- [x] 1.9 Ensure tests follow Go conventions (table-driven, subtests where appropriate)

