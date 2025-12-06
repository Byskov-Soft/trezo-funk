# Change: Add Binary Validator Command

## Why

Function and process creators need a way to validate their binaries before deployment to catch compatibility issues early. Currently, binary validation only happens during deployment, which can lead to failed deployments and wasted time. A standalone validator command allows developers to check binaries locally before attempting deployment.

## What Changes

- Add a standalone binary validator command that can be run from Taskfile
- Command validates binaries using existing `internal/binary` package functionality
- Command can be executed via `go run` to avoid leaving build artifacts
- Add Taskfile task to run the validator
- Validator checks for static Linux AMD64 binary compatibility

## Impact

- Affected specs: `development-environment` (new development tool)
- Affected code:
  - New: `cmd/validate/main.go`
  - Modified: `Taskfile.yml` (add validate task)
- No breaking changes
