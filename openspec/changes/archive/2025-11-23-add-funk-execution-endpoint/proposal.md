# Change: Add Funk Execution Endpoint

## Why

The application needs a way to execute deployed functions on-demand. This endpoint will allow clients to invoke functions by name, with the system handling binary caching, environment variable injection, and payload delivery. The endpoint must efficiently manage binary files on the filesystem to avoid repeated database queries while ensuring binaries are up-to-date based on function update timestamps.

## What Changes

- Add POST `/api/funk/<function-name>` endpoint that executes a deployed function
- Implement database query to retrieve function ID and updated_at timestamp by function name
- Implement database query to retrieve function binary data and environment variables when needed
- Add binary file caching mechanism using path pattern `/tmp/trezo-funk/<id>-<update-time>`
- Accept POST request body (text/JSON) and write to `/tmp/trezo-funk/<id>-<update-time>.json` for function input
- Pass JSON file path as command-line argument to the binary (e.g., `<binary> /tmp/trezo-funk/<id>-<update-time>.json`)
- Implement process execution with environment variable injection (similar to test.go pattern)
- Implement deferred cleanup of old binary files (keep only the latest) after execution, allowing response to be sent first
- Handle function not found errors (404)
- Handle execution errors (500)

## Impact

- Affected specs: `http-api` (new endpoint requirement), `database-schema` (new query requirements)
- Affected code:
  - `internal/server/router.go` (register new route with path parameter)
  - `internal/server/handlers/funk.go` (new handler file)
  - `internal/database/query.go` (new functions for retrieving function metadata, binary, and environment variables)
  - File system operations in `/tmp/trezo-funk/` directory

