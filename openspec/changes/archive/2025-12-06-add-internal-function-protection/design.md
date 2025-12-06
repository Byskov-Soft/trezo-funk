## Context

The automatic internal key injection system provides keys to all functions, but there's no validation mechanism to ensure that callers of internal functions are actually using these keys. Internal functions need protection to prevent unauthorized access from end users or administrators using JWT tokens or management API keys.

## Goals / Non-Goals

### Goals

- Protect internal functions from unauthorized access
- Validate that callers of internal functions are using locked internal keys (confirming they're from running functions)
- Reject unlocked keys as suspicious (may have been leaked or stolen)
- Maintain key pool size when keys are consumed during validation
- Provide clear error responses (401 for missing/invalid key)

### Non-Goals

- Key rotation or expiration (keys are single-use per execution)
- Persistent key storage (keys are in-memory only)
- Key revocation during execution (keys are released after execution completes)
- JWT token support (separate proposal)

## Decisions

### Decision: Locked Key Validation Only

- **What**: Only locked keys (currently in use by running functions) are accepted for internal function calls
- **Why**: Unlocked keys may have been leaked or stolen. Locked keys confirm that a currently running function is making the call
- **Alternatives considered**:
  - Accept any key in pool: Too permissive, doesn't prevent leaked keys
  - Accept only keys assigned to specific function: Too restrictive, functions need to call other functions

### Decision: Key Consumption on Validation

- **What**: When a key is validated for an internal function call, it's removed from the pool and replaced with a new unlocked key
- **Why**: Prevents key reuse and maintains pool size. The key was consumed for authentication, so it should be replaced
- **Alternatives considered**:
  - Keep key locked: Would prevent the calling function from using it again
  - Release key: Would allow reuse, which is less secure

### Decision: Header-Based Key Transmission

- **What**: Internal keys are provided via `INTERNAL_KEY` header or `Authorization: Bearer <internal-key>` header
- **Why**: Standard HTTP authentication pattern, consistent with existing API key authentication
- **Alternatives considered**:
  - Query parameter: Less secure, visible in logs
  - Custom header: More explicit but less standard

### Decision: 401 for All Invalid Keys

- **What**: Return 401 Unauthorized when internal function is called with missing key, invalid key (not in pool), or unlocked key. JWT tokens and API keys will not match any key in the pool, so they also result in 401.
- **Why**: Since we only validate against the locked key pool, we cannot distinguish between "wrong auth type" and "invalid key" - both result in "key not found" or "key not locked". Returning 401 for all invalid cases is simpler and more consistent.
- **Alternatives considered**:
  - 403 for wrong auth type: Would require detecting JWT vs API key format, adds unnecessary complexity
  - Different status codes: Not possible without format detection, which isn't needed

### Decision: Check INTERNAL Flag Before Authentication

- **What**: Check if function has `INTERNAL=true` in environment variables before applying authentication middleware
- **Why**: Allows normal API key authentication for non-internal functions, only applies internal key validation for internal functions
- **Alternatives considered**:
  - Check in middleware: Would require middleware to query database, less efficient
  - Check in handler: More efficient, handler already has function metadata

## Risks / Trade-offs

- **Risk**: Key pool exhaustion if many internal function calls happen simultaneously

  - **Mitigation**: Pool size of 50 keys should be sufficient for typical concurrent execution load. If pool is exhausted, new keys are generated as fallback.

- **Risk**: Performance impact of checking environment variables and validating keys

  - **Mitigation**: Environment variables are already retrieved for function execution, minimal additional overhead. Key validation is a simple in-memory lookup.

- **Risk**: Key validation happens after function metadata retrieval
  - **Mitigation**: Function metadata is needed anyway for execution, so no additional database query is required.

## Migration Plan

- No migration needed - existing functions won't have `INTERNAL=true` set, so behavior is unchanged
- New internal functions can be deployed with `INTERNAL=true` in environment variables
- Existing functions can be updated to add `INTERNAL=true` if needed

## Open Questions

- Should we support both `INTERNAL_KEY` header and `Authorization: Bearer <internal-key>` header, or just one?
  - **Decision**: Support both for flexibility, but prefer `INTERNAL_KEY` header for clarity
