# Test Fixes Required for JWT Authentication

This document identifies tests that need to be fixed due to the introduction of JWT authentication for function execution endpoints.

## Executive Summary

**Breaking Change**: `/api/funk/{name}` endpoint now requires JWT authentication (when `INTERNAL_KEY` header is absent) instead of API key authentication.

**Impact**:

- **11 unit tests** will fail (missing authentication headers)
- **5+ E2E tests** need updates (using API keys instead of JWT)
- **2 test helper functions** need updates (using API_KEY env var)
- **1 unit test** has changed behavior expectations

**Quick Fix Option**: Set `DisableAuth: true` in test config for tests that don't specifically test authentication.

**Proper Fix**: Update tests to use JWT tokens obtained from `/api/auth/login` endpoint, or use `INTERNAL_KEY` headers for function-to-function calls.

## Summary

The breaking change: `/api/funk/{name}` now requires JWT authentication (when `INTERNAL_KEY` header is absent) instead of API key authentication. This affects:

- **Unit tests**: Tests that call funk endpoint without proper authentication
- **E2E tests**: Tests that use API keys for function execution
- **Test helper functions**: Functions that use API keys for function-to-function calls

## Unit Tests (`internal/server/api/funk_test.go`)

### Tests Requiring Authentication Headers

The following tests currently don't provide authentication headers and will fail with 401 Unauthorized:

1. **`TestFunk_Returns200OKWithJSONOutput`** (line 53)

   - **Issue**: No authentication header provided
   - **Fix**: Add JWT token in `Authorization: Bearer <token>` header, or use `DISABLE_AUTH=true` in test config
   - **Note**: Test config has `DisableAuth: false`, so auth is required

2. **`TestFunk_SetsContentTypeHeader`** (line 111)

   - **Issue**: No authentication header provided
   - **Fix**: Add JWT token or set `DisableAuth: true` in test config

3. **`TestFunk_Returns404NotFoundForNonExistentFunction`** (line 156)

   - **Issue**: No authentication header provided
   - **Fix**: Add JWT token or set `DisableAuth: true` in test config

4. **`TestFunk_Returns400BadRequestForInvalidJSON`** (line 191)

   - **Issue**: No authentication header provided
   - **Fix**: Add JWT token or set `DisableAuth: true` in test config

5. **`TestFunk_Returns400BadRequestWhenDataFieldMissing`** (line 221)

   - **Issue**: No authentication header provided
   - **Fix**: Add JWT token or set `DisableAuth: true` in test config

6. **`TestFunk_Returns400BadRequestWhenFunctionNameEmpty`** (line 275)

   - **Issue**: No authentication header provided
   - **Fix**: Add JWT token or set `DisableAuth: true` in test config

7. **`TestFunk_Returns500InternalServerErrorForExecutionErrors`** (line 305)

   - **Issue**: No authentication header provided
   - **Fix**: Add JWT token or set `DisableAuth: true` in test config

8. **`TestFunk_ErrorResponseContainsJSONErrorMessage`** (line 360)

   - **Issue**: No authentication header provided
   - **Fix**: Add JWT token or set `DisableAuth: true` in test config

9. **`TestFunk_HandlesRequestSizeLimit`** (line 386)

   - **Issue**: No authentication header provided
   - **Fix**: Add JWT token or set `DisableAuth: true` in test config

10. **`TestFunk_HandlesContextTimeout`** (line 419)

    - **Issue**: No authentication header provided
    - **Fix**: Add JWT token or set `DisableAuth: true` in test config

11. **`TestFunk_InjectsINTERNAL_KEY`** (line 452)
    - **Issue**: No authentication header provided
    - **Fix**: Add JWT token or set `DisableAuth: true` in test config

### Tests Using API Keys (Need JWT Instead)

12. **`TestFunk_NonInternalFunction_APIKey`** (line 752)
    - **Issue**: Uses API key `Bearer test-api-key` but endpoint now requires JWT
    - **Fix**: Replace API key with valid JWT token, or use `INTERNAL_KEY` header
    - **Note**: Since this is a non-internal function test, should use JWT token

### Tests with Changed Behavior

13. **`TestFunk_NonInternalFunction_InternalKey`** (line 801)
    - **Issue**: Test expects 401 when using internal key on non-internal function
    - **Current behavior**: With new request-based auth, internal keys work for ALL functions (not just internal ones)
    - **Fix**: Update test expectation - internal keys should now work (200 OK), or change test to verify JWT is required when INTERNAL_KEY is absent

## E2E Tests (`e2e-tests/funk_test.go`)

### Tests Using API Keys for Function Execution

1. **`TestFunkExecution_Success_E2E`** (line 20)

   - **Issue**: Uses `addAuthHeader(funkReq, getAPIKey(t))` for function execution
   - **Fix**: Replace with JWT token obtained from login endpoint
   - **Steps**:
     1. Deploy login function (if not already deployed)
     2. Call `POST /api/auth/login` to get JWT token
     3. Use JWT token in `Authorization: Bearer <jwt-token>` header

2. **`TestNonInternalFunction_APIKey_E2E`** (line 1032)

   - **Issue**: Test name and implementation use API key for non-internal function
   - **Fix**: Rename test to `TestNonInternalFunction_JWT_E2E` and use JWT token instead
   - **Steps**: Same as above - get JWT token from login endpoint

3. **`TestFunkExecution_FunctionToFunction_E2E`** (line 606)

   - **Issue**: Uses API key for caller function execution (line 686)
   - **Issue**: Caller function uses `API_KEY` env var (line 653) which won't work anymore
   - **Fix**:
     - For caller function execution: Use JWT token or `INTERNAL_KEY` header
     - For caller function's internal calls: Update `caller-function.go` to use `INTERNAL_KEY` only (remove API_KEY fallback)
   - **Note**: The caller function should use `INTERNAL_KEY` from environment to call other functions

4. **`TestInternalFunction_ValidInternalKey_E2E`** (line 771)
   - **Issue**: Uses API key for caller function execution (line 845)
   - **Fix**: Use JWT token or `INTERNAL_KEY` header for caller function execution
   - **Note**: The caller function internally uses `INTERNAL_KEY` which is correct

### Tests That Should Still Work

5. **`TestInternalFunction_APIKey_E2E`** (line 888)

   - **Status**: Should still work but error message may differ
   - **Current**: Expects 401 when using API key on internal function
   - **New behavior**: Will get 401 but error may be about JWT format or invalid token
   - **Fix**: May need to update error message expectations

6. **`TestInternalFunction_NoKey_E2E`** (line 960)
   - **Status**: Should still work
   - **Current**: Expects 401 when no authentication provided
   - **New behavior**: Same - will get 401
   - **Fix**: None needed, but verify error message is appropriate

## E2E Tests (`e2e-tests/delete_test.go`)

### Tests Using API Keys for Function Execution

1. **`TestDelete_Success_E2E`** (line 20)

   - **Issue**: Uses API key for function execution (line 78) to create cached files
   - **Fix**: Use JWT token from login endpoint

2. **`TestDelete_MultipleCachedFiles_E2E`** (line 208)

   - **Issue**: No function execution in this test, but if added, would need JWT
   - **Fix**: N/A (no function execution currently)

3. **`TestDelete_RunningProcess_E2E`** (line 334)
   - **Issue**: No function execution in this test
   - **Fix**: N/A

## Test Helper Functions

### `e2e-tests/testdata/caller-function.go`

**Issue**: Uses `API_KEY` environment variable as fallback for authentication (lines 71-117)

**Current behavior**:

```go
// Get API_KEY from environment (optional, for current tests since INTERNAL_KEY validation isn't implemented yet)
apiKey := os.Getenv("API_KEY")
// ...
authToken := apiKey
if authToken == "" {
    authToken = internalKey
}
req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", authToken))
```

**Fix Required**:

- Remove `API_KEY` usage entirely
- Use `INTERNAL_KEY` only (which is already available from environment)
- Update comment to reflect that `INTERNAL_KEY` is the correct method for function-to-function calls

**Recommended change**:

```go
// Use INTERNAL_KEY for function-to-function calls
internalKey := os.Getenv("INTERNAL_KEY")
if internalKey == "" {
    // Error handling
}
req.Header.Set("INTERNAL_KEY", internalKey)
// OR
req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", internalKey))
```

### `e2e-tests/testdata/process-caller-function.go`

**Issue**: Uses `API_KEY` environment variable as fallback for authentication (lines 80-82, 146-152)

**Current behavior**: Same as `caller-function.go` - uses `API_KEY` if available, otherwise falls back to `INTERNAL_KEY`

**Fix Required**: Same as `caller-function.go` - remove `API_KEY` usage and use `INTERNAL_KEY` only

## Test Configuration

### `internal/server/api/funk_test.go` - `createTestConfig()`

**Current**:

```go
Auth: config.AuthConfig{
    APIKey:     "test-api-key",
    DisableAuth: false,
}
```

**Options for fixing unit tests**:

1. **Option A**: Set `DisableAuth: true` for tests that don't need authentication testing

   - Pros: Simple, minimal changes
   - Cons: Doesn't test authentication paths

2. **Option B**: Add JWT manager to test config and generate tokens

   - Pros: Tests real authentication flow
   - Cons: More complex, requires JWT manager setup in tests

3. **Option C**: Use `INTERNAL_KEY` headers for all tests
   - Pros: Simple, tests internal key path
   - Cons: Doesn't test JWT path

**Recommendation**: Use Option A for tests that don't specifically test authentication, and Option B for tests that do test authentication.

## Test Helper Functions Needed

### New Helper Functions for E2E Tests

1. **`getJWTToken(t *testing.T) string`**

   - Deploys login function if not exists
   - Calls `/api/auth/login` with test credentials
   - Returns JWT token
   - Caches token for test duration

2. **`addJWTHeader(req *http.Request, token string)`**

   - Adds `Authorization: Bearer <token>` header
   - Similar to existing `addAuthHeader` but for JWT

3. **`ensureLoginFunctionDeployed(t *testing.T)`**
   - Checks if login function exists
   - Deploys it if missing
   - Uses test credentials (username: "testuser", password: "testpass")

## Priority

### High Priority (Tests Will Fail)

- All unit tests in `funk_test.go` without authentication headers
- `TestFunk_NonInternalFunction_APIKey` (uses API key)
- `TestFunkExecution_Success_E2E` (uses API key)
- `TestNonInternalFunction_APIKey_E2E` (uses API key)
- `TestDelete_Success_E2E` (uses API key for function execution)
- `caller-function.go` (uses API_KEY env var)

### Medium Priority (Tests May Have Wrong Expectations)

- `TestFunk_NonInternalFunction_InternalKey` (expects 401, but internal keys now work)
- `TestFunkExecution_FunctionToFunction_E2E` (uses API key for caller)
- `TestInternalFunction_ValidInternalKey_E2E` (uses API key for caller)

### Low Priority (Tests Should Still Work)

- `TestInternalFunction_APIKey_E2E` (may need error message update)
- `TestInternalFunction_NoKey_E2E` (should work as-is)

## Notes

1. **Function-to-function calls**: The new implementation allows `INTERNAL_KEY` to work for ALL functions, not just internal ones. This is by design (request-based authentication).

2. **JWT Manager in tests**: Unit tests will need a JWT manager instance to generate tokens. Consider creating a test helper that sets up a JWT manager with a test secret.

3. **E2E test setup**: E2E tests will need the login function deployed. Consider adding a setup function that ensures the login function is deployed before tests run.

4. **Test isolation**: Some tests may need to ensure JWT_SECRET is set in the test environment for JWT authentication to work.

5. **Backward compatibility**: The `DISABLE_AUTH=true` option still works, so tests can use that as a quick fix, but it's better to test the real authentication flow.
