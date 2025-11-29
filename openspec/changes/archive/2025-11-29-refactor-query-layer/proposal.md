# Change: Refactor Query Layer into Separate Files

## Why

The `internal/database/query.go` file currently contains all database query operations (upsert, get metadata, get binary, get env vars, delete) along with their interfaces and result types. This creates a monolithic file that is harder to navigate and maintain as the number of queries grows. Separating each query into its own file within the `database` package will improve code organization, maintainability, and make it easier to locate specific query implementations.

## What Changes

- Split `query.go` into separate files within the `database` package:
  - `query-upsert.go` - UpsertFunction query and FunctionUpserter interface
  - `query-metadata.go` - GetFunctionMetadata query and FunctionMetadataGetter interface
  - `query-binary.go` - GetFunctionBinary query and FunctionBinaryGetter interface
  - `query-envvars.go` - GetFunctionEnvVars query and FunctionEnvVarsGetter interface
  - `query-delete.go` - DeleteFunction query and FunctionDeleter interface
  - `interfaces.go` - Composite interfaces (FunctionRepository)
  - `types.go` - Shared types (FunctionResult, FunctionMetadata)
- Keep `query_test.go` in the `database` package (no package change needed)
- Maintain backward compatibility by keeping `database.DB` as the receiver for all query methods
- No import changes required since all files remain in the same package

## Impact

- Affected specs: golang-application, testing
- Affected code:
  - `internal/database/query.go` - split into multiple files in same package
  - `internal/database/query_test.go` - remains in database package
  - No import changes needed - all code continues to use `database` package
