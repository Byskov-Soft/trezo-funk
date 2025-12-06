## 1. Implementation

- [x] 1.1 Add ValidateKey method to InternalKeyManager

  - Update `internal/server/service/internalkeymanager/internalkeymanager.go`
  - Add `ValidateKey(key string) (bool, error)` method
  - Method searches key pool for matching key
  - If key not found, return `false, nil`
  - If key found but unlocked, return `false, nil` (suspicious, may have been leaked)
  - If key found and locked, return `true, nil` (valid)
  - When key is valid, remove it from pool and generate new unlocked key (maintain pool size)
  - Ensure thread-safe access with mutex
  - Follow existing service patterns

- [x] 1.2 Update funk handler to check for INTERNAL flag

  - Update `internal/server/api/funk.go`
  - After retrieving function metadata, retrieve environment variables from database
  - Check if function has `INTERNAL=true` or `INTERNAL=1` in environment variables
  - If function is internal, skip API key authentication and validate internal key instead
  - If function is not internal, use existing API key authentication

- [x] 1.3 Add internal key validation logic to funk handler

  - Update `internal/server/api/funk.go`
  - Extract `INTERNAL_KEY` from request header (check both `INTERNAL_KEY` header and `Authorization: Bearer <key>` header)
  - If `INTERNAL_KEY` header is missing and function is internal, return 401 Unauthorized
  - Call `InternalKeyManager.ValidateKey()` with provided key
  - If key is invalid (not found in pool, not locked, or wrong format), return 401 Unauthorized
  - If key is valid (locked), proceed with function execution
  - Note: JWT tokens and API keys will not match any key in the pool, so they will also result in 401 Unauthorized

- [x] 1.4 Update authentication middleware behavior for internal functions

  - Review `internal/server/middleware/auth.go`
  - Ensure middleware doesn't interfere with internal function authentication
  - Internal function authentication happens in handler before middleware (or middleware is bypassed for internal functions)
  - Non-internal functions continue to use existing API key authentication

- [x] 1.5 Add unit tests for ValidateKey method

  - Create or update `internal/server/service/internalkeymanager/internalkeymanager_test.go`
  - Test ValidateKey with valid locked key (should return true and consume key)
  - Test ValidateKey with invalid key (not in pool, should return false)
  - Test ValidateKey with unlocked key (should return false, suspicious)
  - Test ValidateKey maintains pool size after consuming key
  - Test ValidateKey is thread-safe (concurrent access)

- [x] 1.6 Add integration tests for internal function protection

  - Update `internal/server/api/funk_test.go` or create new test file
  - Test internal function with valid internal key (should succeed)
  - Test internal function with missing internal key (should return 401)
  - Test internal function with invalid internal key (should return 401)
  - Test internal function with unlocked key (should return 401)
  - Test internal function with API key instead of internal key (should return 401, key not in pool)
  - Test non-internal function with API key (should work as before)
  - Test non-internal function with internal key (should fail with 401, requires API key)

- [x] 1.7 Add end-to-end tests for internal function protection

  - Update `e2e-tests/funk_test.go` or create new test file
  - Deploy function with `INTERNAL=true` in environment variables
  - Test calling internal function with valid internal key from another function
  - Test calling internal function with API key (should fail with 401, key not in pool)
  - Test calling internal function without key (should fail with 401)
  - Test calling non-internal function with API key (should work as before)

- [x] 1.8 Update documentation

  - Update `docs/environment-variables.md` to document `INTERNAL=true` flag
  - Document that internal functions require internal keys, not API keys
  - Document error codes (401 for missing/invalid key - includes keys not in pool, unlocked keys, and wrong auth types)
