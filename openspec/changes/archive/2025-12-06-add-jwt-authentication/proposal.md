# Change: Add JWT Authentication for Function Execution

## Why

Currently, function execution endpoints use the same API key authentication as management endpoints. End users (front-end applications) need a user-friendly authentication mechanism where users can log in and receive tokens for subsequent function calls. The server should remain agnostic about authentication backends—it delegates credential validation to a user-deployed "login" function.

## What Changes

- **BREAKING**: `/api/funk/{name}` now requires JWT authentication when called without `INTERNAL_ID` header
- **IMPORTANT**: Functions are neither "internal" nor "user-facing" by nature. The authentication method is determined by the request context:
  - If `INTERNAL_ID` header is provided → use internal key authentication (function-to-function calls)
  - If `INTERNAL_ID` header is NOT provided → require JWT authentication (end-user calls)
- Add new public endpoint `POST /api/auth/login` that executes a reserved "login" function and issues JWT tokens
- Block `POST /api/funk/login` (return 404) to prevent direct execution of the login function
- Add JWT service for token generation and validation
- Add JWT configuration variables (`JWT_SECRET`, `JWT_EXPIRATION`)
- Prevent deploying "login" function with `PROCESS=true`

## Impact

- Affected specs: `http-api`, `application-configuration`, `golang-application`
- Affected code:
  - `internal/config/config.go` - JWT configuration
  - `internal/server/service/jwtmanager/` - new JWT service
  - `internal/server/api/auth.go` - new auth endpoint
  - `internal/server/api/funk.go` - JWT validation instead of API key
  - `internal/server/router.go` - new routes
  - `internal/server/service/deployer/` - block PROCESS=true for login function

