## 1. Extract Helper Functions

- [x] 1.1 Extract `validateProcessCanStart()` helper function that checks if process exists, is not running, and is not disabled
- [x] 1.2 Extract `getProcessResources()` helper function that retrieves binary and environment variables from database
- [x] 1.3 Extract `prepareEnvironmentVariables()` helper function that adds PROCESS=true and handles nil maps
- [x] 1.4 Extract `ensureProcessEnabled()` helper function that sets enabled flag if nil
- [x] 1.5 Extract `getFunctionMetadata()` helper function (already exists, verify it's used consistently)
- [x] 1.6 Extract `validateProcessExists()` helper function for enable/disable operations

## 2. Refactor StartProcess Function

- [x] 2.1 Refactor `StartProcess()` to use extracted helper functions
- [x] 2.2 Move `StartProcess()` implementation to `process_start.go`
- [x] 2.3 Ensure function is under 50 lines after refactoring
- [x] 2.4 Verify all error handling and edge cases are preserved

## 3. Refactor StopProcess Function

- [x] 3.1 Extract common metadata retrieval pattern into helper
- [x] 3.2 Move `StopProcess()` implementation to `process_stop.go`
- [x] 3.3 Ensure function is under 50 lines after refactoring
- [x] 3.4 Verify all error handling is preserved

## 4. Refactor Enable/Disable Functions

- [x] 4.1 Extract common "is process" validation logic into helper
- [x] 4.2 Move `DisableProcess()` and `EnableProcess()` to `process_enable_disable.go`
- [x] 4.3 Ensure both functions are under 50 lines after refactoring
- [x] 4.4 Verify all error handling is preserved

## 5. File Organization

- [x] 5.1 Move helper functions to `process_helpers.go`
- [x] 5.2 Keep service struct, types, and constructor in `processmanager.go`
- [x] 5.3 Keep `GetProcessOverview()` in `processmanager.go` (or move if it makes sense)
- [x] 5.4 Verify all files compile and package structure is correct

## 6. Testing and Validation

- [x] 6.1 Run existing tests (if any) to ensure behavior is preserved
- [x] 6.2 Add unit tests for extracted helper functions
- [x] 6.3 Add integration tests for refactored service methods
- [x] 6.4 Verify all error paths are tested
- [x] 6.5 Run `go vet` and `gofmt` to ensure code quality
- [x] 6.6 Verify no functionality is lost compared to original implementation

