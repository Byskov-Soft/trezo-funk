## 1. Create Utils Package Structure

- [x] 1.1 Create `internal/server/service/runner/utils/` directory
- [x] 1.2 Create `internal/server/service/runner/utils/binary.go` file
- [x] 1.3 Define `BinaryCheckResult` struct to hold diagnostic information
- [x] 1.4 Define `CheckBinary` function signature

## 2. Extract Binary Validation Functions

- [x] 2.1 Extract ELF magic byte validation logic
- [x] 2.2 Extract file size and integrity verification logic
- [x] 2.3 Extract ELF header validation logic
- [x] 2.4 Extract architecture detection logic (file command, uname)
- [x] 2.5 Extract shared library dependency analysis (readelf)
- [x] 2.6 Extract interpreter verification logic
- [x] 2.7 Extract ldd fallback checking logic

## 3. Implement CheckBinary Function

- [x] 3.1 Implement `CheckBinary(binaryPath string) (*BinaryCheckResult, error)` function
- [x] 3.2 Aggregate all diagnostic checks into single function
- [x] 3.3 Return structured result with all diagnostic information
- [x] 3.4 Handle missing tools gracefully (readelf, file, uname, ldd)
- [x] 3.5 Log all diagnostic information

## 4. Refactor Runner Service

- [x] 4.1 Update `cacheBinary` to use utils package for validation
- [x] 4.2 Update `executeFunction` to call `CheckBinary` when execution fails
- [x] 4.3 Remove duplicate validation code from runner.go
- [x] 4.4 Ensure all existing logging is preserved

## 5. Testing

- [x] 5.1 Add unit tests for binary checker utils
- [x] 5.2 Test with valid ELF binaries
- [x] 5.3 Test with invalid binaries
- [x] 5.4 Test with missing system tools
- [x] 5.5 Verify runner service still works correctly after refactoring
