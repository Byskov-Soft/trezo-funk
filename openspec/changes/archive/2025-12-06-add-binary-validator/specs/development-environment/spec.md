## ADDED Requirements

### Requirement: Binary Validator Command

The system SHALL provide a standalone command-line tool for validating binary compatibility with trezo-funk before deployment.

#### Scenario: Validate binary from command line

- **WHEN** developer runs `go run ./cmd/validate <binary-path>`
- **THEN** command reads binary file from filesystem
- **AND** command uses `internal/binary.CheckBinary()` for validation
- **AND** command outputs validation results (errors, warnings)
- **AND** command exits with code 0 if binary is valid
- **AND** command exits with non-zero code if binary has errors

#### Scenario: Taskfile integration

- **WHEN** developer runs `task validate <binary-path>`
- **THEN** Taskfile executes validator using `go run`
- **AND** no build artifacts are created
- **AND** validation results are displayed

#### Scenario: Validation checks

- **WHEN** validator checks a binary
- **THEN** validator checks for static linking (no dynamic dependencies)
- **AND** validator checks for Linux AMD64 architecture
- **AND** validator checks for valid ELF format
- **AND** validator checks for executable permissions
- **AND** validator reports any missing interpreters or libraries
- **AND** validator provides clear error messages for incompatible binaries

#### Scenario: Import access

- **WHEN** validator command imports from `internal/binary` package
- **THEN** import succeeds without errors
- **AND** validator can use `CheckBinary()` function
- **AND** validator can use `BinaryCheckResult` type

