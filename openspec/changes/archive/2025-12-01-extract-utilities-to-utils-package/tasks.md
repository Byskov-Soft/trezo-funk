## 1. Extract File Path Utilities

- [x] 1.1 Create `internal/utils/paths.go` with path generation functions
- [x] 1.2 Move `generateBinaryPath()` from runner service (adapt signature if needed)
- [x] 1.3 Move `generateJSONPaths()` from runner service (adapt signature if needed)
- [x] 1.4 Move `resolveAbsolutePaths()` from runner service (adapt signature if needed)
- [x] 1.5 Update runner service to import and use utils package
- [x] 1.6 Write tests for path utilities in `internal/utils/paths_test.go`
- [x] 1.7 Verify runner service tests still pass

## 2. Extract Unique ID Generation

- [x] 2.1 Create `internal/utils/id.go` with unique ID generation function
- [x] 2.2 Move `generateUniqueID()` from runner service
- [x] 2.3 Update runner service to import and use utils package
- [x] 2.4 Write tests for ID generation in `internal/utils/id_test.go`
- [x] 2.5 Verify runner service tests still pass

## 3. Extract File Cleanup Utilities

- [x] 3.1 Create `internal/utils/files.go` with file cleanup functions
- [x] 3.2 Move `cleanupJSONFiles()` from runner service
- [x] 3.3 Move `cleanupFiles()` logic from deleter service (adapt to be reusable)
- [x] 3.4 Update runner service to import and use utils package
- [x] 3.5 Update deleter service to import and use utils package
- [x] 3.6 Write tests for file utilities in `internal/utils/files_test.go`
- [x] 3.7 Verify runner and deleter service tests still pass

## 4. Extract Error Response Utilities

- [x] 4.1 Create `internal/utils/http.go` with HTTP response utilities
- [x] 4.2 Move `respondError()` function to utils (consolidate duplicates)
- [x] 4.3 Move `ErrorResponse` type to utils package
- [x] 4.4 Update all API handlers to import and use utils package:
  - [x] 4.4.1 `internal/server/api/deploy.go`
  - [x] 4.4.2 `internal/server/api/funk.go`
  - [x] 4.4.3 `internal/server/api/resource_delete.go`
  - [x] 4.4.4 `internal/server/api/process_start.go`
  - [x] 4.4.5 `internal/server/api/process_stop.go`
  - [x] 4.4.6 `internal/server/api/process_enable.go`
  - [x] 4.4.7 `internal/server/api/process_disable.go`
- [x] 4.5 Update API handler tests to import ErrorResponse from utils
- [x] 4.6 Write tests for HTTP utilities in `internal/utils/http_test.go`
- [x] 4.7 Verify all API handler tests still pass

## 5. Extract Environment Variable Utilities

- [x] 5.1 Create `internal/utils/env.go` with environment variable utilities
- [x] 5.2 Move `buildCommandEnvironment()` from runner service (adapt signature if needed)
- [x] 5.3 Update runner service to import and use utils package
- [x] 5.4 Write tests for environment utilities in `internal/utils/env_test.go`
- [x] 5.5 Verify runner service tests still pass

## 6. Validation and Cleanup

- [x] 6.1 Run all tests to ensure no functionality is lost
- [x] 6.2 Verify no circular dependencies introduced
- [x] 6.3 Check that all imports are updated correctly
- [x] 6.4 Remove any unused imports from updated files
- [x] 6.5 Verify code compiles without errors
- [x] 6.6 Run linter and fix any issues
