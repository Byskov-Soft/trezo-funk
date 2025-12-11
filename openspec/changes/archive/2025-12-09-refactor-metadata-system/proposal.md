# Change: Refactor Metadata System

## Why

The current system uses `PROCESS=true` as a special environment variable to identify long-running processes. However, as the system evolves, we need a more structured metadata system that:

1. Uses a consistent `META_` prefix for all metadata variables to clearly distinguish them from user-defined environment variables
2. Supports multiple function types (default functions, processes, upload handlers) through `META_TYPE`
3. Enables metadata-driven behavior configuration (e.g., `META_RUN_METHOD` for upload handlers, `META_LOG_LEVEL` and `META_LOG_PREFIX` for logging)
4. Provides validation to fail deployment on unknown `META_TYPE` values, preventing misconfiguration
5. Simplifies execution by passing all metadata variables to functions/processes (no filtering needed)

This change aligns with the functions-side repository where metadata is defined in YML and flattened to `META_` prefixed variables during deployment.

## What Changes

**BREAKING**: This change modifies how function types are identified and how metadata is handled.

- Replace `PROCESS=true` check with `META_TYPE=process` for identifying long-running processes
- Add validation to only allow upload handlers where `META_TYPE=upload-handler` in upload endpoint
- `META_TYPE` is required for all deployments (no default value)
- Normal functions use `META_TYPE=default`
- Add validation to fail deployment on missing or unknown `META_TYPE` values (only `default`, `process`, `upload-handler` allowed)
- Upload handlers now use `META_RUN_METHOD` instead of form field `RUN_METHOD` (read from function metadata)
- Support `META_LOG_LEVEL` and `META_LOG_PREFIX` metadata variables
- Pass all metadata variables (all `META_*` prefixed) like any other variables given on deployment to functions and processes when running them (no filtering)
- Update process detection logic to check `META_TYPE=process` instead of `PROCESS=true`
- Update upload handler validation to check `META_TYPE=upload-handler` instead of just checking function existence
- Remove special handling of `PROCESS=true` (no longer filter it out before storing in database)

## Impact

- Affected specs: `http-api` (deployment validation, upload handler validation, process detection), `golang-application` (deployment service, runner, process runner, upload handler)
- Affected code:
  - `internal/server/service/deployer/deployer.go` - Replace `PROCESS=true` check with `META_TYPE` validation
  - `internal/server/api/upload.go` - Validate `META_TYPE=upload-handler` and use `META_RUN_METHOD`
  - `internal/server/service/runner/runner.go` - Pass all metadata variables to functions
  - `internal/server/service/processrunner/processrunner.go` - Pass all metadata variables to processes
  - `internal/database/query-process.go` - Update process detection logic
  - All code that checks `PROCESS=true` needs to check `META_TYPE=process` instead
- Breaking changes: Existing deployments using `PROCESS=true` will need to be redeployed with `META_TYPE=process`
