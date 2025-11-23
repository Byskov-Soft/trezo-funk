# Change: Add API Test Endpoint

## Why

A test endpoint is needed to validate the process execution and STDOUT capture mechanism that will be used for the serverless function execution framework. This endpoint will serve as a proof-of-concept for executing external scripts and capturing their output, which is a core capability required for the framework.

## What Changes

- Add GET `/api/test` endpoint that creates and executes a test shell script
- Create `/tmp/trezo-funk-test.sh` file if it doesn't exist (with content: `echo "Hello trezo-funk-test"`)
- Execute the script using Go's `os/exec` package and capture STDOUT output
- Return the captured output as the HTTP response
- Establish handler organization pattern: create `internal/server/handlers/` package and move `handleHealth` to `handlers/health.go`, create `handlers/test.go` for the new handler

## Design Approach

Handlers will be organized in a separate `handlers` package (`internal/server/handlers/`). Each handler will be a function that takes `*server.Server` as a parameter and returns `http.HandlerFunc`. This pattern allows:

- Clear separation of concerns (handlers in their own package)
- Dependency injection (server passed to handlers)
- Easy testing (handlers can be tested independently)
- Clean router registration: `router.Get("/health", handlers.Health(s))`

## Impact

- Affected specs: `http-api` (new endpoint requirement), `golang-application` (handler organization pattern)
- Affected code:
  - `internal/server/router.go` (import handlers package, register routes using handlers)
  - `internal/server/server.go` (remove `handleHealth` method)
  - `internal/server/handlers/health.go` (new file, move health handler from `server.go`)
  - `internal/server/handlers/test.go` (new file for test handler)
