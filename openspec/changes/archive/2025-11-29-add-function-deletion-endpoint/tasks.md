# Implementation Tasks

## 1. Database Layer

- [x] 1.1 Add `FunctionDeleter` interface in `internal/database/query.go`
- [x] 1.2 Implement `DeleteFunction(ctx, name)` method on `DB` struct
- [x] 1.3 Add unit tests for `DeleteFunction()` with mock database
- [x] 1.4 Add integration tests for `DeleteFunction()` with real database

## 2. Service Layer

- [x] 2.1 Create deletion service in `internal/server/service/deleter/` (or extend existing service)
- [x] 2.2 Implement filesystem cleanup logic for binary and JSON files
- [x] 2.3 Handle pattern matching to avoid deleting similarly-named functions
- [x] 2.4 Add unit tests for deletion service with mocked database
- [x] 2.5 Add tests for filesystem cleanup logic

## 3. HTTP Handler

- [x] 3.1 Create DELETE handler in `internal/server/api/delete.go`
- [x] 3.2 Extract function name from URL path parameter
- [x] 3.3 Delegate deletion to service layer
- [x] 3.4 Return 200 OK with no body (idempotent behavior)
- [x] 3.5 Create `internal/server/api/delete_test.go` following funk_test.go pattern
- [x] 3.6 Add test: successful deletion with real file cleanup (200 OK, empty body)
- [x] 3.7 Add test: idempotent deletion of non-existent function (200 OK, empty body)
- [x] 3.8 Add test: filesystem cleanup with multiple files (verify all deleted)
- [x] 3.9 Add test: filesystem cleanup failure handling (still 200 OK)
- [x] 3.10 Add test: database error returns 500 Internal Server Error
- [x] 3.11 Add test: empty function name returns 400 Bad Request
- [x] 3.12 Add test: error responses have correct Content-Type (application/json)

## 4. Router Configuration

- [x] 4.1 Register DELETE route in `internal/server/router.go`
- [x] 4.2 Ensure route pattern matches: `DELETE /api/funk/{name}`

## 5. Documentation

- [x] 5.1 Update relevant documentation if needed
- [x] 5.2 Ensure all tests pass with new functionality

