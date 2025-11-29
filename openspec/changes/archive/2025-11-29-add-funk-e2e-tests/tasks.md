# Implementation Tasks

## 1. Create Test Function Binary

- [x] 1.1 Create Go test function that reads environment variables and input payload from JSON file
- [x] 1.2 Function outputs JSON containing both env vars and payload data
- [x] 1.3 Compile function binary for use in e2e tests
- [x] 1.4 Document function behavior and expected output format

## 2. Funk Execution E2E Test

- [x] 2.1 Create `e2e-tests/funk_test.go` file
- [x] 2.2 Implement test helper functions for deploying test function
- [x] 2.3 Implement test helper functions for executing function via HTTP
- [x] 2.4 Add test: Successful function execution with env vars and payload
  - Deploy function with environment variables
  - Execute function with JSON payload containing "data" field
  - Verify response status is 200 OK
  - Verify response Content-Type is application/json
  - Verify response JSON contains env vars that were set
  - Verify response JSON contains input payload data
- [x] 2.5 Add test: Function not found returns 404
- [x] 2.6 Add test: Missing "data" field returns 400 Bad Request
- [x] 2.7 Add test: Invalid JSON request body returns 400 Bad Request
- [x] 2.8 Add test: Binary caching (verify binary is reused on second execution)
- [x] 2.9 Add test cleanup (delete test function after test)

## 3. Function Deletion E2E Test

- [x] 3.1 Create `e2e-tests/delete_test.go` file
- [x] 3.2 Implement test helper functions for deploying test function
- [x] 3.3 Implement test helper functions for creating cached files
- [x] 3.4 Add test: Successful function deletion
  - Deploy function with environment variables
  - Create cached binary and JSON files in `/tmp/trezo-funk/`
  - Execute DELETE request to `/api/funk/<function-name>`
  - Verify response status is 200 OK
  - Verify response body is empty
  - Verify function is deleted from database
  - Verify environment variables are deleted (CASCADE)
  - Verify cached binary files are deleted
  - Verify cached JSON files are deleted
- [x] 3.5 Add test: Idempotent deletion (delete non-existent function returns 200 OK)
- [x] 3.6 Add test: Deletion with multiple cached files (verify all are deleted)
- [x] 3.7 Add test: Deletion cleanup (verify no leftover test data)

## 4. Test Organization and Documentation

- [x] 4.1 Ensure test files follow Go conventions and existing e2e test patterns
- [x] 4.2 Add documentation comments explaining test dependencies
- [x] 4.3 Verify all tests can run via `bin/test-e2e.sh`
- [x] 4.4 Ensure test cleanup doesn't interfere with other tests

