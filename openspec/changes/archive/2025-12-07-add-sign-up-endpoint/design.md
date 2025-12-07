## Context

The `Login` handler in `internal/server/api/auth.go` contains logic that will be duplicated when implementing the `SignUp` handler:

- Request body reading and parsing (with size limits)
- JSON request validation
- Function execution via runner
- Execution error handling and HTTP status code mapping

To maintain DRY principles and improve maintainability, we should extract common functionality into shared helper functions before implementing sign-up.

## Goals / Non-Goals

**Goals:**

- Extract common request parsing logic into reusable helper
- Extract common execution error handling into reusable helper
- Refactor Login handler to use extracted helpers
- Implement SignUp handler using the same helpers
- Maintain 100% backward compatibility for Login endpoint

**Non-Goals:**

- Changing Login endpoint behavior or response format
- Extracting JWT-specific logic (only used by Login)
- Creating a new package or service layer (helpers stay in `api` package)

## Decisions

**Decision: Extract helpers in `auth.go` file**

- **What**: Create `parseAuthRequest` and `handleExecutionError` helper functions in the same file
- **Why**: These helpers are specific to auth endpoints (login/sign-up) and don't need to be shared with other handlers. Keeping them in `auth.go` maintains cohesion.
- **Alternatives considered**:
  - Put in `errors.go`: Rejected because `parseAuthRequest` is not an error handler
  - Create `auth_helpers.go`: Rejected as unnecessary file split for small helpers
  - Put in `utils` package: Rejected because these are HTTP/API-specific, not general utilities

**Decision: Helper function signatures**

- **What**:
  - `parseAuthRequest(r *http.Request) (map[string]interface{}, error)` - returns data field or error
  - `handleExecutionError(w http.ResponseWriter, err error, functionName string)` - handles error and writes response
- **Why**: Simple, focused functions that can be easily tested and reused
- **Note**: `handleExecutionError` writes the response directly (doesn't return) to match existing patterns in `errors.go`

**Decision: Sign-up response handling**

- **What**: Sign-up returns function output directly as JSON (no format validation beyond JSON validity)
- **Why**: Provides maximum flexibility for different registration workflows (some may return user ID, some may return success message, etc.)
- **Contrast**: Login has specific format requirements (login, user_id, claims) because it needs to generate JWT tokens

## Implementation Approach

1. Extract `parseAuthRequest` helper that:

   - Limits request size to 100 MB
   - Reads and parses JSON body
   - Extracts "data" field
   - Returns standardized errors

2. Extract `handleExecutionError` helper that:

   - Maps `runner.ExecutionError` types to HTTP status codes:
     - NotFound → 404
     - Validation → 400
     - Timeout → 408
     - Default → 500
   - Uses `utils.RespondError` for consistent error format

3. Refactor `Login` handler to use helpers (verify all tests still pass)

4. Implement `SignUp` handler using the same helpers, but:
   - No JWT manager check
   - No response format validation
   - Just validate output is valid JSON and return it

## Risks / Trade-offs

- **Risk**: Refactoring Login might introduce bugs

  - **Mitigation**: Run all existing tests after refactoring, ensure Login behavior is unchanged

- **Trade-off**: Helpers are specific to auth endpoints, not general-purpose
  - **Acceptable**: Keeps code organized and avoids over-engineering. If other endpoints need similar logic later, we can extract further.
