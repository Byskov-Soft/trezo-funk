# Design: Binary Validator Command

## Context

The project already has comprehensive binary validation logic in `internal/binary/binary.go` with `CheckBinary()` and `ValidateBinaryInMemory()` functions. We need a standalone command-line tool that developers can run locally to validate binaries before deployment.

## Goals / Non-Goals

### Goals
- Provide a simple command-line tool for binary validation
- Reuse existing validation logic from `internal/binary` package
- Avoid leaving build artifacts (use `go run` instead of building)
- Integrate with Taskfile for easy access
- Provide clear, actionable error messages

### Non-Goals
- Not creating a separate validation library (reuse existing)
- Not supporting validation of binaries in memory (only filesystem-based)
- Not adding new validation logic (use existing `CheckBinary()`)

## Decisions

### Decision: Command Location

**Option 1: `cmd/validate/main.go` (Recommended)**
- Follows Go project conventions (matches `cmd/server/`)
- Standard Go package structure
- Can be run with `go run ./cmd/validate`

**Option 2: `bin/validate.go`**
- User's initial preference
- Non-standard Go location (bin/ typically for built binaries)
- Still works with `go run ./bin/validate.go`

**Chosen**: Option 1 (`cmd/validate/main.go`) following Go conventions, but implementation can be adjusted if user prefers `bin/validate.go`.

### Decision: Execution Method

**Option 1: `go run` (Recommended)**
- No build artifacts left behind
- Matches user's requirement to avoid artifacts
- Simple: `go run ./cmd/validate <binary-path>`

**Option 2: Build binary**
- Faster execution after first build
- Leaves binary artifact
- Requires cleanup

**Chosen**: Option 1 (`go run`) to avoid artifacts.

### Decision: Import Access

**Question**: Does `/internal` prevent importing from `internal/binary/binary.go`?

**Answer**: No. In Go, `internal/` packages can be imported by packages in the same parent directory tree. Since `cmd/validate/` (or `bin/validate.go`) would be at the root level, it CAN import `internal/binary/` without issues.

## Implementation Details

1. **Command Structure**:
   - Accept binary path as command-line argument
   - Read binary file from filesystem
   - Call `binary.CheckBinary(binaryPath)` for comprehensive validation
   - Parse `BinaryCheckResult` for errors and warnings
   - Exit with appropriate code (0 = valid, 1+ = invalid)

2. **Output Format**:
   - Print errors to stderr
   - Print warnings to stdout or stderr
   - Provide summary of validation results
   - Exit code indicates success/failure

3. **Taskfile Integration**:
   ```yaml
   validate:
     desc: Validate a binary for trezo-funk compatibility
     cmds:
       - go run ./cmd/validate {{.CLI_ARGS}}
   ```

## Risks / Trade-offs

- **Risk**: Validation might be slower than deployment-time validation (filesystem checks)
  - **Mitigation**: Acceptable for local development tool; deployment still validates

- **Risk**: Different environment might have different tool availability (file, readelf, ldd)
  - **Mitigation**: Existing `CheckBinary()` handles missing tools gracefully

## Open Questions

1. Should the validator support validating binaries from stdin or only file paths?
   - **Decision**: Start with file paths only (simpler, matches common use case)

2. Should we validate in-memory binary data or only filesystem-based?
   - **Decision**: Filesystem-based only (uses `CheckBinary()` which provides more comprehensive checks)

