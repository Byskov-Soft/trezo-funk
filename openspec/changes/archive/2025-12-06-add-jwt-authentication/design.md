## Context

End users accessing deployed functions need a standard authentication mechanism (JWT) rather than sharing API keys. The server delegates credential validation to a user-deployed "login" function, allowing flexibility in authentication backends (LDAP, OAuth, database, etc.).

**Stakeholders**: End users, frontend developers, function developers, system administrators

## Goals / Non-Goals

**Goals**:
- Provide JWT-based authentication for function execution
- Delegate authentication logic to user-deployed "login" function
- Keep management endpoints (deploy, process control, status) on API key authentication
- Support function-to-function calls via `INTERNAL_ID` header (bypasses JWT requirement)

**Non-Goals**:
- Token refresh endpoint (can be added later)
- Token revocation/blacklist (stateless approach for simplicity)
- Multiple authentication backends (handled by user's login function)
- JWT for management endpoints (keep API key)
- Function-level "internal" vs "user-facing" distinction (authentication is request-based, not function-based)

## Decisions

### Decision: Stateless JWT validation
- **What**: JWTs are self-validating via cryptographic signatures. Server stores only the secret key, not issued tokens.
- **Why**: No memory/database lookup per request, scales horizontally, tokens survive server restarts
- **Trade-off**: Cannot revoke tokens before expiration (acceptable for initial implementation)

### Decision: HMAC-SHA256 signing algorithm
- **What**: Use HS256 for JWT signing
- **Why**: Simple, widely supported, single secret key for both signing and verification
- **Alternatives**: RS256 (asymmetric) - more complex, better for distributed systems with public key verification

### Decision: Reserved "login" function name
- **What**: Function named "login" is reserved for authentication
- **Why**: Clear convention, prevents accidental exposure via `/api/funk/login`
- **Constraint**: Cannot deploy other functions named "login"

### Decision: Request-based authentication (INTERNAL_ID presence)
- **What**: Authentication method is determined by request context, not function properties:
  - If `INTERNAL_ID` header is provided → validate as internal key (function-to-function call)
  - If `INTERNAL_ID` header is absent → require JWT authentication (end-user call)
- **Why**: Allows any function to be called both by end users and by other functions, providing flexibility without requiring function-level configuration
- **Note**: Functions are not marked as "internal" or "user-facing" - they're just functions that can be called in different contexts

### Decision: Detect JWT by structure (3 dot-separated parts)
- **What**: If Bearer token has format `xxx.yyy.zzz` and `INTERNAL_ID` header is absent, treat as JWT; otherwise reject
- **Why**: Simple, reliable detection without trying to parse as JWT first
- **Note**: When `INTERNAL_ID` is present, JWT validation is skipped

### Decision: Login function cannot be a process
- **What**: Reject deployment of "login" function with `PROCESS=true`
- **Why**: Login must be synchronous request/response, not a long-running process

## Authentication Matrix

| Endpoint                     | Auth Method        | Notes                              |
| ---------------------------- | ------------------ | ---------------------------------- |
| `GET /health`                | None               | Public health check                |
| `POST /api/auth/login`       | None               | Public, executes login function    |
| `POST /api/funk/login`       | —                  | Blocked (404)                      |
| `POST /api/funk/{name}`      | JWT or Internal Key | **BREAKING**: Was API key. Authentication method determined by request: |
|                              |                    | - If `INTERNAL_ID` header present → validate internal key (function-to-function) |
|                              |                    | - If `INTERNAL_ID` header absent → require JWT (end-user calls) |
| `POST /api/deploy`           | API key            | Management endpoint                |
| `POST /api/process/*`        | API key            | Management endpoint                |
| `DELETE /api/resource/*`     | API key            | Management endpoint                |
| `GET /api/status`            | API key            | Management endpoint                |
| `GET /api/test`              | API key            | Management endpoint                |

**Important Note**: Functions are not inherently "internal" or "user-facing". The authentication method is determined by whether the caller provides an `INTERNAL_ID` header, not by any property of the function itself. This allows any function to be called either:
- By end users (with JWT tokens)
- By other functions (with `INTERNAL_ID` header)

## Login Function Contract

**Input** (server sends to function):
```json
{ "data": { "username": "...", "password": "...", ...any fields } }
```

**Output** (function must return):
```json
// Success:
{ "login": "success", "user_id": "user123", "claims": { "role": "admin", ... } }

// Failure:
{ "login": "failure", "reason": "invalid credentials" }
```

- `login`: Required. Must be `"success"` or `"failure"`.
- `user_id`: Required on success. Embedded in the JWT `sub` claim.
- `claims`: Optional. Custom claims embedded in the JWT payload.
- `reason`: Optional on failure. Returned to the client.

## JWT Structure

Standard JWT with:
- `sub`: user_id from login function
- `iat`: issued at timestamp
- `exp`: expiration timestamp (based on JWT_EXPIRATION)
- Custom claims from login function response

## Risks / Trade-offs

| Risk | Mitigation |
| ---- | ---------- |
| Cannot revoke tokens before expiration | Use short expiration times; add blacklist later if needed |
| Breaking change for function execution | Document migration path; clear error messages |
| JWT_SECRET exposure | Must be at least 32 characters; never logged |
| Login function failure blocks all auth | Standard function error handling; clear error responses |

## Migration Plan

1. Deploy login function that validates credentials against your backend
2. Configure `JWT_SECRET` and optionally `JWT_EXPIRATION`
3. Update clients to:
   - Call `POST /api/auth/login` to get JWT
   - Use JWT in `Authorization: Bearer <token>` for function calls
4. Remove API key usage from function execution clients

## Open Questions

None - all questions resolved in initial discussion.

