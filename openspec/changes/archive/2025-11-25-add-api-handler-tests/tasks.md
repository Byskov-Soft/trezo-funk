## 1. Health Handler Tests

- [x] 1.1 Create `internal/server/api/health_test.go` with test structure
- [x] 1.2 Create mock database interface for health check tests
- [x] 1.3 Test Health returns 200 with database status "connected" when DB is healthy
- [x] 1.4 Test Health returns 200 with database status "disconnected" when DB ping fails
- [x] 1.5 Test Health sets Content-Type header to application/json
- [x] 1.6 Test Health response body contains valid JSON with status and database fields
- [x] 1.7 Test Health handles context timeout correctly

## 2. Test Handler Tests

- [x] 2.1 Create `internal/server/api/test_test.go` with test structure
- [x] 2.2 Test Test endpoint returns 200 with script output when script executes successfully
- [x] 2.3 Test Test endpoint creates script file when it doesn't exist
- [x] 2.4 Test Test endpoint uses existing script file when it already exists
- [x] 2.5 Test Test endpoint returns 500 when script creation fails
- [x] 2.6 Test Test endpoint returns 500 when script execution fails
- [x] 2.7 Test Test endpoint sets Content-Type header to text/plain

## 3. Deploy Handler Tests

- [x] 3.1 Create `internal/server/api/deploy_test.go` with test structure
- [x] 3.2 Create mock deployer service interface for deploy handler tests
- [x] 3.3 Test Deploy returns 201 Created for new function deployment
- [x] 3.4 Test Deploy returns 200 OK for function update (IsUpdate=true)
- [x] 3.5 Test Deploy response body contains correct JSON structure with function metadata
- [x] 3.6 Test Deploy sets Content-Type header to application/json
- [x] 3.7 Test Deploy returns 400 Bad Request for parse errors
- [x] 3.8 Test Deploy returns 400 Bad Request for validation errors
- [x] 3.9 Test Deploy returns 500 Internal Server Error for database errors
- [x] 3.10 Test Deploy error response contains JSON error message
- [x] 3.11 Test Deploy handles context timeout correctly

## 4. Funk Handler Tests

- [x] 4.1 Create `internal/server/api/funk_test.go` with test structure
- [x] 4.2 Create mock runner service interface for funk handler tests
- [x] 4.3 Test Funk returns 200 OK with JSON output for successful execution
- [x] 4.4 Test Funk sets Content-Type header to application/json
- [x] 4.5 Test Funk returns 404 Not Found for non-existent function
- [x] 4.6 Test Funk returns 400 Bad Request for invalid JSON request body
- [x] 4.7 Test Funk returns 400 Bad Request when "data" field is missing
- [x] 4.8 Test Funk returns 400 Bad Request when function name is empty
- [x] 4.9 Test Funk returns 500 Internal Server Error for execution errors
- [x] 4.10 Test Funk error response contains JSON error message
- [x] 4.11 Test Funk handles request size limit correctly (100 MB max)
- [x] 4.12 Test Funk handles context timeout correctly

## 5. Validation

- [x] 5.1 Run `go test ./internal/server/api/...` to verify all tests pass
- [x] 5.2 Run `go test -v ./internal/server/api/...` to verify test output
- [x] 5.3 Run `go test -cover ./internal/server/api/...` to verify test coverage
- [x] 5.4 Verify all tests use httptest package for HTTP testing
- [x] 5.5 Verify all tests mock service dependencies using interfaces
- [x] 5.6 Verify all tests validate HTTP status codes, headers, and response formats
