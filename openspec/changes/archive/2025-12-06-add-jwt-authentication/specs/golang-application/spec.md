## ADDED Requirements

### Requirement: JWT Manager Service

The application SHALL provide a JWT manager service component that handles token generation and validation.

#### Scenario: JWT manager service structure

- **WHEN** JWT manager code is examined
- **THEN** `internal/server/service/jwtmanager/` directory exists
- **AND** service provides a `JWTManager` struct
- **AND** service accepts JWT configuration (secret, expiration) in constructor
- **AND** service provides `GenerateToken` method for creating JWTs
- **AND** service provides `ValidateToken` method for verifying JWTs

#### Scenario: Token generation

- **WHEN** `GenerateToken(userID string, claims map[string]interface{})` is called
- **THEN** service creates JWT with standard claims:
  - `sub`: userID parameter
  - `iat`: current timestamp
  - `exp`: current timestamp plus configured expiration
- **AND** custom claims from parameter are merged into token
- **AND** token is signed using HMAC-SHA256 with configured secret
- **AND** signed token string is returned

#### Scenario: Token validation

- **WHEN** `ValidateToken(tokenString string)` is called
- **THEN** service parses token string
- **AND** service verifies signature using configured secret
- **AND** service checks token is not expired (`exp` claim)
- **AND** if valid, returns parsed claims including `sub` (user ID)
- **AND** if invalid, returns error with reason (expired, invalid signature, malformed)

#### Scenario: Claims struct

- **WHEN** JWT manager types are examined
- **THEN** `Claims` struct is defined with:
  - `UserID` (string) - from `sub` claim
  - `ExpiresAt` (time.Time) - from `exp` claim
  - `IssuedAt` (time.Time) - from `iat` claim
  - `Custom` (map[string]interface{}) - custom claims from login function

#### Scenario: JWT manager testability

- **WHEN** JWT manager is tested
- **THEN** service can be tested with known secret and expiration
- **AND** token generation produces valid, parseable tokens
- **AND** token validation correctly identifies expired and invalid tokens
- **AND** all edge cases are tested (missing claims, tampered tokens)

#### Scenario: JWT manager nil handling

- **WHEN** JWT manager is not initialized (JWT_SECRET not configured)
- **THEN** service is nil
- **AND** callers must check for nil before using service
- **AND** auth endpoint returns 503 when JWT manager is nil

### Requirement: Auth Handler Component

The application SHALL provide an auth handler component for the login endpoint.

#### Scenario: Auth handler structure

- **WHEN** auth handler code is examined
- **THEN** `internal/server/api/auth.go` file exists
- **AND** handler provides `Login` function that returns `http.HandlerFunc`
- **AND** handler accepts JWT manager and function runner as dependencies
- **AND** handler executes "login" function and processes result

#### Scenario: Login response parsing

- **WHEN** auth handler processes login function output
- **THEN** handler parses JSON output from login function
- **AND** handler checks for `login` field (required)
- **AND** handler checks for `user_id` field (required on success)
- **AND** handler extracts optional `claims` field
- **AND** handler extracts optional `reason` field (on failure)

#### Scenario: Auth handler error handling

- **WHEN** auth handler encounters errors
- **THEN** function execution errors return 500 Internal Server Error
- **AND** login function not found returns 503 Service Unavailable
- **AND** invalid login function response returns 500 Internal Server Error
- **AND** login failure returns 401 Unauthorized with reason

