## 1. Configuration

- [x] 1.1 Add `JWTConfig` struct to `internal/config/config.go` with `Secret` and `Expiration` fields
- [x] 1.2 Load `JWT_SECRET` and `JWT_EXPIRATION` environment variables in `Load()` function
- [x] 1.3 Add JWT configuration validation (warn if secret < 32 chars, parse expiration duration)
- [x] 1.4 Update `.env-example` with JWT configuration variables and documentation
- [x] 1.5 Write unit tests for JWT configuration loading and validation

## 2. JWT Manager Service

- [x] 2.1 Create `internal/server/service/jwtmanager/jwtmanager.go` with `JWTManager` struct
- [x] 2.2 Implement `NewJWTManager(secret string, expiration time.Duration)` constructor
- [x] 2.3 Implement `GenerateToken(userID string, claims map[string]interface{}) (string, error)` method
- [x] 2.4 Implement `ValidateToken(tokenString string) (*Claims, error)` method
- [x] 2.5 Define `Claims` struct with `UserID`, `ExpiresAt`, `IssuedAt`, `Custom` fields
- [x] 2.6 Write unit tests for token generation and validation (valid, expired, tampered, malformed)

## 3. Auth Login Endpoint

- [x] 3.1 Create `internal/server/api/auth.go` with `Login` handler function
- [x] 3.2 Implement login function execution (call runner with "login" function name)
- [x] 3.3 Implement login response parsing (extract `login`, `user_id`, `claims`, `reason` fields)
- [x] 3.4 Implement JWT generation on successful login
- [x] 3.5 Implement error handling (function not found, execution error, invalid response, login failure)
- [x] 3.6 Write unit tests for auth handler (success, failure, edge cases)

## 4. Route Configuration

- [x] 4.1 Add `POST /api/auth/login` route (public, no authentication)
- [x] 4.2 Block `POST /api/funk/login` route (return 404)
- [x] 4.3 Initialize JWT manager in server (nil if JWT_SECRET not configured)
- [x] 4.4 Pass JWT manager to auth handler

## 5. Funk Endpoint JWT Authentication

- [x] 5.1 Modify `internal/server/api/funk.go` to detect JWT format (three dot-separated parts)
- [x] 5.2 Replace API key validation with JWT validation for non-internal functions
- [x] 5.3 Inject JWT manager into funk handler
- [x] 5.4 Update error messages for JWT authentication failures
- [x] 5.5 Write unit tests for JWT authentication in funk handler

## 6. Login Function Deployment Restriction

- [x] 6.1 Modify deployment service to detect "login" function name
- [x] 6.2 Reject deployment if function name is "login" and `PROCESS=true` is set
- [x] 6.3 Write unit tests for login function deployment restrictions

## 7. Documentation

- [x] 7.1 Update `docs/environment-variables.md` with JWT configuration
- [x] 7.2 Document login function contract (input/output format)
- [x] 7.3 Document migration from API key to JWT for function execution

## 8. End-to-End Testing

- [x] 8.1 Create e2e test for login flow (deploy login function, authenticate, call function)
- [x] 8.2 Create e2e test for JWT expiration
- [x] 8.3 Create e2e test for blocked `/api/funk/login` route
- [x] 8.4 Create e2e test for login function deployment restrictions

