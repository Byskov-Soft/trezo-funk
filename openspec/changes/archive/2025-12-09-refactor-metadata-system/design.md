# Design: Metadata System Refactoring

## Context

Currently, the system uses `PROCESS=true` as a special environment variable to identify long-running processes. This variable is filtered out before storing in the database and checked during deployment and execution. As the system grows, we need a more structured approach to metadata that:

- Clearly distinguishes metadata from user-defined environment variables
- Supports multiple function types (default, process, upload-handler)
- Enables metadata-driven configuration (run methods, logging settings)
- Provides validation to prevent misconfiguration

The functions-side repository defines metadata in YML format and flattens it to `META_*` prefixed variables during deployment, which aligns with this change.

## Goals / Non-Goals

### Goals

- Replace `PROCESS=true` with `META_TYPE=process` for process identification
- Support `META_TYPE=default` for normal functions
- Support `META_TYPE=upload-handler` for upload handler functions
- Validate `META_TYPE` during deployment (fail on unknown values)
- Validate upload handlers have `META_TYPE=upload-handler` before accepting uploads
- Use `META_RUN_METHOD` from function metadata instead of form field for upload handlers
- Support `META_LOG_LEVEL` and `META_LOG_PREFIX` metadata variables
- Pass all metadata variables to functions and processes (no filtering)

### Non-Goals

- Migration tooling for existing `PROCESS=true` deployments (manual redeployment required)
- Backward compatibility with `PROCESS=true` (breaking change)
- Additional metadata variables beyond those specified (extensible for future)

## Decisions

### Decision: Use `META_` prefix for all metadata variables

**Rationale**:
- Clear distinction from user-defined environment variables
- Consistent with functions-side repository convention
- Easy to identify and filter metadata variables if needed
- Prevents naming conflicts with user variables

**Alternatives considered**:
- Keep `PROCESS=true` and add `META_*` for new metadata - Inconsistent, confusing
- Use different prefix (e.g., `TREZO_*`) - Less aligned with functions-side convention
- No prefix, use reserved names - Harder to distinguish, more conflict-prone

### Decision: Store all metadata variables in database (no filtering)

**Rationale**:
- Simpler implementation (no special filtering logic)
- Functions can access their own metadata if needed
- Consistent with how other environment variables are handled
- Easier to debug and inspect

**Alternatives considered**:
- Filter out `META_*` variables before storing - More complex, less transparent
- Store in separate metadata table - Schema change, more complex queries

### Decision: Validate `META_TYPE` during deployment

**Rationale**:
- Fail fast on misconfiguration
- Prevent deployment of functions with invalid types
- Clear error messages guide users to correct configuration
- `META_TYPE` is required (no default value)

**Allowed values**: `default`, `process`, `upload-handler`
**Required**: Yes - deployment fails if `META_TYPE` is not provided

### Decision: Upload handlers use `META_RUN_METHOD` from metadata

**Rationale**:
- Configuration lives with the function, not the request
- Consistent with metadata-driven approach
- Function defines its own execution behavior

**Alternatives considered**:
- Keep `RUN_METHOD` as form field - Less consistent, requires per-request configuration
- Support both (form field overrides metadata) - More complex, less clear

## Risks / Trade-offs

### Risk: Breaking change for existing deployments

**Mitigation**: 
- Clear documentation of required changes
- Users must redeploy functions with new metadata format
- No automatic migration (manual redeployment)

### Risk: Existing database records without `META_TYPE`

**Mitigation**:
- `META_TYPE` is required for all new deployments
- Existing functions without `META_TYPE` will need to be redeployed with proper metadata
- No backward compatibility - all functions must have `META_TYPE` set

### Risk: Upload handlers without `META_TYPE=upload-handler` won't work

**Mitigation**:
- Validation error during deployment guides users
- Upload endpoint validation provides clear error message
- Documentation explains requirement

## Migration Plan

1. **Deployment**: Update deployment service to:
   - Check `META_TYPE` instead of `PROCESS=true`
   - Validate `META_TYPE` value
   - Store all metadata variables (no filtering)

2. **Process Detection**: Update all process detection logic to check `META_TYPE=process`

3. **Upload Handler Validation**: Add validation in upload endpoint to check `META_TYPE=upload-handler`

4. **Execution**: Update runner and process runner to pass all metadata variables

5. **Database**: No schema changes needed (metadata stored as environment variables)

6. **Existing Deployments**: Users must redeploy functions with new metadata format

## Open Questions

- Should we support a transition period where both `PROCESS=true` and `META_TYPE=process` work? (Decision: No, clean break is simpler)
- Should `META_TYPE` be required or default to `default` if not provided? (Decision: Required - no backward compatibility, all deployments must specify `META_TYPE`)

