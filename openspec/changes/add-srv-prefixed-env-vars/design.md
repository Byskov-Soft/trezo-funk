## Context

Functions and processes need to make HTTP calls to other functions. Currently, they must hardcode the server URL or rely on environment variables that may not be consistently named. The server creates some environment variables (like `JSON_OUT`) but these don't follow a consistent naming pattern to distinguish them from user-defined variables.

Additionally, functions need to know the server's protocol and port to construct URLs for function-to-function calls. While the host can always be assumed as "localhost" in function-to-function scenarios, the protocol and port are not currently provided.

## Goals / Non-Goals

### Goals

- Provide consistent `SRV_` prefix for all server-created environment variables
- Enable functions to construct server URLs using `SRV_PROTOCOL` and `SRV_PORT`
- Maintain backward compatibility where possible (though `JSON_OUT` → `SRV_JSON_OUT` is a breaking change)

### Non-Goals

- Providing `SRV_HOST` (always "localhost" for function-to-function calls)
- SSL/HTTPS support (will be added later, protocol defaults to "http" for now)
- Changing how metadata variables (`META_*`) are handled

## Decisions

### Decision: Use `SRV_` Prefix for Server Variables

**Rationale**:

- Clear distinction from user-defined variables
- Consistent with `META_` prefix for metadata variables
- Makes it obvious which variables are provided by the server infrastructure

**Alternatives considered**:

- `SERVER_` prefix - Too generic, could conflict with user variables
- `FUNK_` prefix - Too specific to the framework name
- No prefix - Current approach, but unclear which variables are server-provided

### Decision: Rename `JSON_OUT` to `SRV_JSON_OUT` and `INTERNAL_KEY` to `SRV_INTERNAL_KEY`

**Rationale**:

- Follows the new `SRV_` prefix convention
- Makes it clear these are server-provided variables
- Consistent with other server variables

**Migration**: These are breaking changes. Functions must be updated to use `SRV_JSON_OUT` instead of `JSON_OUT` and `SRV_INTERNAL_KEY` instead of `INTERNAL_KEY`.

**Note on HTTP Headers**: When functions forward the internal key in HTTP headers for function-to-function calls, they must use the `INTERNAL_KEY` header name (not `SRV_INTERNAL_KEY`). The `SRV_` prefix is only for environment variable names to distinguish server-provided variables. The HTTP protocol uses the standard `INTERNAL_KEY` header name.

### Decision: Add `SRV_PROTOCOL` and `SRV_PORT` Variables

**Rationale**:

- Functions need protocol and port to construct URLs
- Host is always "localhost" in function-to-function scenarios (no need for `SRV_HOST`)
- Protocol defaults to "http" until SSL support is added

**Implementation**:

- `SRV_PROTOCOL`: String value ("http" for now, "https" when SSL is added)
- `SRV_PORT`: Integer value from `SERVER_PORT` config (default 8080)

### Decision: Pass Server Config to Environment Builders

**Rationale**:

- `BuildCommandEnvironment` and process runner need access to server configuration
- Options:
  1. Pass entire config object
  2. Pass individual values (port, protocol)
  3. Access config via global/singleton

**Chosen**: Pass individual values (port, protocol) to keep functions focused and testable. Protocol can be a simple string parameter (defaults to "http"), port comes from config.

## Risks / Trade-offs

### Breaking Change Risk

- **Risk**: Existing functions using `JSON_OUT` will break
- **Mitigation**: Update all test functions and documentation. This is an intentional breaking change to establish the new convention.

### Configuration Access

- **Risk**: `BuildCommandEnvironment` and process runner need server config
- **Mitigation**: Pass config values as parameters rather than accessing global state, keeping functions testable

### Protocol Default

- **Risk**: Hardcoding "http" may need to be changed when SSL is added
- **Mitigation**: Protocol value will be determined from server configuration when SSL support is added. For now, defaulting to "http" is acceptable.

## Migration Plan

1. Update `BuildCommandEnvironment` to use `SRV_JSON_OUT` and add `SRV_PROTOCOL`/`SRV_PORT`
2. Update process runner to add `SRV_PROTOCOL`/`SRV_PORT`
3. Update all test functions to use `SRV_JSON_OUT`
4. Update documentation
5. Update E2E tests

## Open Questions

- None at this time
