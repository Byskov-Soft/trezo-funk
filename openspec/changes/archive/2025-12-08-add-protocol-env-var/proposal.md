# Change: Add PROTOCOL Environment Variable

## Why

Functions and processes need to construct URLs when calling other functions. Currently, they have no way to know whether to use `http://` or `https://` when building these URLs. This is especially important when distinguishing between test mode (no certificate, uses http) and production mode (with certificate, uses https).

By providing a `PROTOCOL` environment variable alongside `INTERNAL_KEY`, functions can properly construct URLs for function-to-function calls without hardcoding the protocol.

## What Changes

- Add `PROTOCOL` environment variable that is automatically injected into all function executions (both regular functions and long-running processes)
- Create utility function in `internal/utils/http.go` that returns the protocol (initially always returns "http")
- Update function runner to inject `PROTOCOL` alongside `INTERNAL_KEY`
- Update process runner to inject `PROTOCOL` alongside `INTERNAL_KEY`
- The utility function will be updated later when HTTPS support is implemented

## Impact

- Affected specs:
  - `http-api` - Automatic `PROTOCOL` injection for all function executions
- Affected code:
  - `internal/utils/http.go` - New function to get protocol (returns "http" for now)
  - `internal/server/service/runner/runner.go` - Inject `PROTOCOL` before function execution
  - `internal/server/service/processrunner/processrunner.go` - Inject `PROTOCOL` for long-running processes
- Breaking changes: None - this only adds an optional environment variable that functions can use
