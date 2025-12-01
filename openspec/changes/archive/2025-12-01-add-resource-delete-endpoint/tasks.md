## 1. Implementation

- [x] 1.1 Extend DeletionService to accept ProcessManagementService dependency
- [x] 1.2 Add process stopping logic to DeletionService.Delete() method
- [x] 1.3 Create ResourceDelete handler in `internal/server/api/resource_delete.go`
- [x] 1.4 Register DELETE route `/api/resource/{name}/delete` in router.go
- [x] 1.5 Update Server struct to pass ProcessManagementService to deletion service

## 2. Testing

- [x] 2.1 Add unit tests for DeletionService with process stopping scenarios
- [x] 2.2 Add handler tests for ResourceDelete endpoint
- [x] 2.3 Test deletion of running process (should stop first)
- [x] 2.4 Test deletion of stopped process (should delete directly)
- [x] 2.5 Test deletion of regular function (not a process)
- [x] 2.6 Test idempotent behavior (deleting non-existent resource)
- [x] 2.7 Test error handling (process stop failure, database failure)

## 3. Validation

- [x] 3.1 Run existing tests to ensure no regressions
- [x] 3.2 Validate OpenSpec proposal with `openspec validate add-resource-delete-endpoint --strict`

