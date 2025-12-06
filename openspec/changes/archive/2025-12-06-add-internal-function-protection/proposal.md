# Change: Add Internal Function Protection

## Why

Functions marked as internal should only be callable by other functions (or processes) using internal keys, not by end users with JWT tokens or administrators with management API keys. This provides security isolation between user-facing functions and internal infrastructure functions.

The automatic internal key injection system (from `add-automatic-internal-key`) provides keys to functions, but there's no mechanism to validate that callers of internal functions are actually using these keys. This change adds validation to ensure only functions with valid locked internal keys can call internal functions.

## What Changes

- Functions can be marked as internal by setting `INTERNAL=true` (or `INTERNAL=1`) in their environment variables during deployment
- When a function is executed, trezo-funk checks if the function has `INTERNAL=true` in its stored environment variables
- If the function is internal, trezo-funk validates that the caller provided an `INTERNAL_KEY` in the request header
- The provided `INTERNAL_KEY` must match one of the LOCKED keys in the in-memory pool (keys managed by the automatic INTERNAL_KEY injection system)
- If the key is unlocked, that's suspicious and should be rejected (it means no function is currently using it, so it may have been leaked or stolen)
- Only locked keys are valid because they confirm that a currently running function is using it to make the call
- When a key is validated for an internal function call, remove it from the pool and generate a new unlocked key (maintaining pool size)
- Functions marked with `INTERNAL=true` should only accept internal keys (JWT tokens and management API keys will not match any key in the pool and will be rejected)
- If `INTERNAL_KEY` is missing or invalid (not in pool, not locked, or wrong format), return 401 Unauthorized

The key distinction:

- Automatically provided `INTERNAL_KEY`: Always injected as an environment variable to ALL functions at execution time, so functions can use it when calling other internal functions
- Checked `INTERNAL_KEY`: Must be provided in the HTTP request header when calling an internal function, and gets validated against the pool before execution

## Impact

- Affected specs:
  - `http-api` - Function execution endpoint must check for `INTERNAL=true` of the function to be called and validate internal keys (server does this before running the function)
  - `golang-application` - InternalKeyManager must provide key validation method
- Affected code:
  - `internal/server/api/funk.go` - Check function environment variables for `INTERNAL=true` and validate internal key
  - `internal/server/service/internalkeymanager/internalkeymanager.go` - Add `ValidateKey(key string) (bool, error)` method
  - `internal/server/middleware/auth.go` - May need updates to handle internal key validation before API key check
- Breaking changes: None - existing functions won't have `INTERNAL=true` set, so behavior is unchanged for them
