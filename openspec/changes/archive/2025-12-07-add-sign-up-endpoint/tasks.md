## 1. Refactoring (DRY)

- [x] 1.1 Extract common request parsing logic in `internal/server/api/auth.go`

  - [x] 1.1.1 Create `parseAuthRequest` helper function for reading and parsing JSON request body with "data" field
  - [x] 1.1.2 Include request size limiting (100 MB) in helper
  - [x] 1.1.3 Return standardized error responses for parsing failures

- [x] 1.2 Extract common function execution error handling in `internal/server/api/auth.go`
  - [x] 1.2.1 Create `handleExecutionError` helper function that maps `runner.ExecutionError` types to HTTP status codes
  - [x] 1.2.2 Handle NotFound, Validation, Timeout, and other execution error types
  - [x] 1.2.3 Refactor Login handler to use the new helper functions

## 2. Implementation

- [x] 2.1 Add SignUp handler function in `internal/server/api/auth.go`

  - [x] 2.1.1 Create SignUp handler that executes "sign-up" function
  - [x] 2.1.2 Use extracted helper functions for request parsing and error handling
  - [x] 2.1.3 Ensure no response format restrictions (return function output as-is using `api.RespondJSON`)
  - [x] 2.1.4 Validate function output is valid JSON before returning

- [x] 2.2 Add route registration in `internal/server/router.go`

  - [x] 2.2.1 Add `POST /api/auth/sign-up` route (public, no authentication)
  - [x] 2.2.2 Add `POST /api/funk/sign-up` route that returns 404 (block direct execution)

- [x] 2.3 Add deployment restrictions in `internal/server/service/deployer/deployer.go`

  - [x] 2.3.1 Block deployment of "sign-up" function with PROCESS=true
  - [x] 2.3.2 Allow deployment of "sign-up" function without PROCESS=true

- [x] 2.4 Write unit tests for refactored helpers

  - [x] 2.4.1 Test `parseAuthRequest` with valid and invalid inputs
  - [x] 2.4.2 Test `handleExecutionError` with different error types

- [x] 2.5 Write unit tests for SignUp handler

  - [x] 2.5.1 Test successful sign-up execution
  - [x] 2.5.2 Test sign-up function not found
  - [x] 2.5.3 Test execution errors
  - [x] 2.5.4 Test response format flexibility (various JSON responses)

- [x] 2.6 Write unit tests for reserved name blocking

  - [x] 2.6.1 Test `/api/funk/sign-up` returns 404
  - [x] 2.6.2 Test deployment restrictions

- [x] 2.7 Write integration/e2e tests
  - [x] 2.7.1 Test full sign-up flow via `/api/auth/sign-up`
  - [x] 2.7.2 Test that sign-up function cannot be called via `/api/funk/sign-up`
  - [x] 2.7.3 Test deployment of sign-up function
  - [x] 2.7.4 Verify Login handler still works after refactoring
