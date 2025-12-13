# Change: Add SRV\_ Prefixed Environment Variables

## Why

Currently, server-created environment variables like `JSON_OUT` are passed to functions/processes without a clear prefix to distinguish them from user-defined variables. Additionally, functions need to know the server's protocol and port to make function-to-function calls, but this information is not currently provided.

This change introduces a consistent `SRV_` prefix for all server-created environment variables, making it clear which variables are provided by the server infrastructure. It also adds `SRV_PROTOCOL` and `SRV_PORT` variables to enable functions to construct URLs for function-to-function calls.

## What Changes

- **BREAKING**: `JSON_OUT` environment variable is renamed to `SRV_JSON_OUT` for all function and process executions
- **BREAKING**: `INTERNAL_KEY` environment variable is renamed to `SRV_INTERNAL_KEY` for all function and process executions
- Add `SRV_PROTOCOL` environment variable (defaults to "http" for now, will support "https" when SSL is added)
- Add `SRV_PORT` environment variable containing the server's listening port (from `SERVER_PORT` config, default 8080)
- All server-created environment variables now use the `SRV_` prefix to distinguish them from user-defined and metadata variables
- Functions can construct server URLs using `SRV_PROTOCOL` and `SRV_PORT` (host is always "localhost" for function-to-function calls)
- **Note**: When functions forward the internal key in HTTP headers for function-to-function calls, they must use the `INTERNAL_KEY` header name (not `SRV_INTERNAL_KEY`) - the `SRV_` prefix is only for the environment variable name

## Impact

- Affected specs: `http-api` (function execution and process management)
- Affected code:
  - `internal/utils/env.go` - `BuildCommandEnvironment` function (rename `JSON_OUT` to `SRV_JSON_OUT`, add `SRV_PROTOCOL` and `SRV_PORT`)
  - `internal/server/service/runner/runner.go` - Function execution (rename `INTERNAL_KEY` to `SRV_INTERNAL_KEY` in env vars, uses `BuildCommandEnvironment`)
  - `internal/server/service/processrunner/processrunner.go` - Process execution (rename `INTERNAL_KEY` to `SRV_INTERNAL_KEY`, add `SRV_PROTOCOL` and `SRV_PORT`)
  - `internal/utils/env_test.go` - Update tests for renamed variables
  - All test functions and documentation that reference `JSON_OUT` or `INTERNAL_KEY` need to be updated
  - E2E tests may need updates if they check for `JSON_OUT` or `INTERNAL_KEY`
