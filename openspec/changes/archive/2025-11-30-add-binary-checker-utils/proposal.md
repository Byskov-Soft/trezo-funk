# Change: Add Binary Checker Utils

## Why

During troubleshooting of function execution failures, we added extensive binary validation and diagnostic checks directly in the runner service. These checks include ELF validation, architecture detection, shared library dependency analysis, and interpreter verification. These utilities should be extracted into a reusable package so they can be used when function execution fails with "function execution failed" errors, making debugging easier and keeping the runner service focused on execution logic.

## What Changes

- Create `internal/server/service/runner/utils/` package for binary checking utilities
- Extract binary validation functions from `runner.go` into the utils package:
  - ELF magic byte validation
  - File size and integrity verification
  - ELF header validation
  - Architecture detection (file command, uname)
  - Shared library dependency analysis (readelf, ldd)
  - Interpreter/dynamic linker verification
- Add `CheckBinary` function that performs comprehensive binary diagnostics
- Update runner service to use the utils package when execution fails
- Keep existing validation in `cacheBinary` but refactor to use shared utilities
- Add logging for all diagnostic information

## Impact

- **Affected specs**: `golang-application`
- **Affected code**:
  - `internal/server/service/runner/runner.go` - Refactor to use utils package
  - `internal/server/service/runner/utils/` - New package with binary checking utilities
- **No breaking changes**: This is a refactoring that improves code organization
