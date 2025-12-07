# User Authentication

trezo-funk uses JWT tokens for authentication. Developers deploy "login" and "sign-up" functions that handle authentication logic. Client applications (web apps, mobile apps, etc.) call these endpoints on behalf of end users and use the returned JWT tokens for subsequent API calls.

## Reserved Function Names

Both `login` and `sign-up` are reserved function names with the following restrictions:

- Must be deployed with the exact name (case-sensitive)
- Cannot be called via `/api/funk/{name}` (returns 404)
- Cannot be deployed as long-running processes (`PROCESS=true` is blocked)
- Environment variables are configured during deployment, same as any other function

## Login Function

### Function Contract

Receives credentials from the client application and must return a structured JSON response.

**Example Input (from client):**

```json
{
  "data": {
    "username": "user@example.com",
    "password": "secret123"
  }
}
```

**Required Response Format:**

Your function must return one of two response types:

**Success Response (function returns):**

```json
{
  "login": "success",
  "user_id": "user123",
  "claims": {
    "role": "admin",
    "department": "engineering"
  }
}
```

**Required fields:**

- `login`: Must be exactly `"success"`
- `user_id`: Required (embedded in JWT as `sub` claim)
- `claims`: Optional object (embedded in JWT payload)

**Failure Response (function returns):**

```json
{
  "login": "failure",
  "reason": "invalid credentials"
}
```

**Required fields:**

- `login`: Must be exactly `"failure"`
- `reason`: Optional string (included in server's error response)

Only these fields are processed; other fields are ignored.

**Server Response to Client:**

- **If function returns `"login": "success"`**: Server returns `200 OK` with:

  ```json
  {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
  ```

  The JWT token contains `user_id` (as `sub` claim) and `claims`.

- **If function returns `"login": "failure"`**: Server returns `401 Unauthorized` with:
  ```json
  {
    "error": "authentication failed",
    "reason": "invalid credentials"
  }
  ```
  The `reason` field comes from your function's response.

## Sign-Up Function

### Function Contract

Receives registration data from the client application and can return any valid JSON structure. No format restrictions.

**Input example (from client):**

```json
{
  "data": {
    "username": "newuser",
    "email": "user@example.com",
    "password": "secret123"
  }
}
```

**Response:** Any valid JSON (returned directly to client application)

## API Endpoints

These endpoints are called by client applications (web apps, mobile apps, etc.) on behalf of end users.

### `POST /api/auth/login`

See [Login Function](#login-function) section for request format and response details.

**Error Response Codes:**

- `400`: Invalid request format or validation error
- `401`: Authentication failed (when function returns `"login": "failure"`)
- `404`: Login function not deployed
- `408`: Function execution timeout
- `500`: Function execution error or invalid JSON response
- `503`: JWT authentication not configured (JWT_SECRET not set)

### `POST /api/auth/sign-up`

See [Sign-Up Function](#sign-up-function) section for request format and response details.

**Error Response Codes:**

- `400`: Invalid request format or validation error
- `404`: Sign-up function not deployed
- `408`: Function execution timeout
- `500`: Function execution error or invalid JSON response

## Example Flow

**1. Developer deploys functions:**

```json
{
  "name": "login",
  "env": {
    "DATABASE_HOST": "localhost",
    "DATABASE_USER": "myuser",
    "DATABASE_PASSWORD": "mypass"
  }
}
```

Sign-up deployment is similar (would use `"name": "sign-up"`).

**2. Client application calls sign-up endpoint:**

```bash
curl -X POST http://localhost:8080/api/auth/sign-up \
  -H "Content-Type: application/json" \
  -d '{"data": {"username": "newuser", "email": "user@example.com", "password": "secret123"}}'
```

**3. Client application calls login endpoint:**

```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"data": {"username": "user@example.com", "password": "secret123"}}'
```

**4. Client application calls function API with JWT token:**

```bash
curl -X POST http://localhost:8080/api/funk/my-function \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"data": {"input": "value"}}'
```

## Notes

- JWT tokens are stateless and cryptographically validated
- Client applications include the JWT token in the `Authorization: Bearer <token>` header when calling function endpoints
- Function-to-function calls use `INTERNAL_KEY` headers, not JWT
- Management endpoints use API key authentication, not JWT
