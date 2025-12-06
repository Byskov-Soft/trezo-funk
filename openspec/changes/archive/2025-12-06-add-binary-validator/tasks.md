## 1. Implementation

- [x] 1.1 Create validator command file (`cmd/validate/main.go` or `bin/validate.go`)
- [x] 1.2 Implement command-line argument parsing (accept binary path)
- [x] 1.3 Import and use `internal/binary` package for validation
- [x] 1.4 Implement validation logic using `CheckBinary()` for filesystem-based checks
- [x] 1.5 Add appropriate exit codes (0 for valid, non-zero for invalid)
- [x] 1.6 Add clear error/warning output formatting
- [x] 1.7 Add Taskfile task to run validator (using `go run` to avoid artifacts)

## 2. Testing

- [x] 2.1 Test with valid static Linux AMD64 binary
- [x] 2.2 Test with dynamically linked binary (should warn/error)
- [x] 2.3 Test with wrong architecture binary (should warn/error)
- [x] 2.4 Test with non-existent file path
- [x] 2.5 Test with invalid binary format
- [x] 2.6 Verify Taskfile task works correctly

