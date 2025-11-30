## ADDED Requirements

### Requirement: Binary Checker Utilities

The application SHALL provide a binary checker utility package that performs comprehensive diagnostics on executable binaries to aid in debugging function execution failures.

#### Scenario: Binary checker package structure

- **WHEN** binary checker utilities are examined
- **THEN** `internal/server/service/runner/utils/` package exists
- **AND** package provides `CheckBinary` function for comprehensive binary diagnostics
- **AND** package provides structured result type containing diagnostic information

#### Scenario: ELF validation

- **WHEN** `CheckBinary` is called with a binary path
- **THEN** function validates ELF magic bytes (0x7F "ELF")
- **AND** function validates ELF header is present and correct
- **AND** function logs validation results

#### Scenario: File integrity verification

- **WHEN** `CheckBinary` is called with a binary path
- **THEN** function verifies file exists and is readable
- **AND** function verifies file is not a directory
- **AND** function checks file permissions and executability
- **AND** function logs file metadata (size, mode, permissions)

#### Scenario: Architecture detection

- **WHEN** `CheckBinary` is called with a binary path
- **THEN** function attempts to detect binary architecture using `file` command (if available)
- **AND** function attempts to detect container architecture using `uname` command (if available)
- **AND** function logs architecture information for comparison
- **AND** function handles missing tools gracefully

#### Scenario: Shared library dependency analysis

- **WHEN** `CheckBinary` is called with a binary path
- **THEN** function uses `readelf -d` to analyze dynamic section (if available)
- **AND** function identifies required shared libraries (NEEDED entries)
- **AND** function identifies required interpreter/dynamic linker (INTERP entries)
- **AND** function verifies interpreter exists on filesystem
- **AND** function logs all dependency information
- **AND** function falls back to `ldd` if readelf is unavailable

#### Scenario: Binary checker integration with runner

- **WHEN** function execution fails with "function execution failed" error
- **THEN** runner service calls `CheckBinary` to gather diagnostic information
- **AND** all diagnostic information is logged before returning error
- **AND** runner service uses binary checker utilities during binary caching validation

#### Scenario: Graceful tool availability handling

- **WHEN** `CheckBinary` is called and system tools are unavailable
- **THEN** function continues with available checks
- **AND** function logs which tools are missing
- **AND** function does not fail due to missing tools
- **AND** function returns partial diagnostic information
