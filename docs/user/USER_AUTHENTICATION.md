# User Authentication

trezo-funk uses JWT tokens for user authentication. The server delegates authentication logic to a user-deployed "login" function, making it agnostic about authentication methods (database, LDAP, OAuth, etc.).

## Login Function

### Deployment

Deploy a function named "login" using the standard deployment endpoint. The server is agnostic about the login method—you implement whatever authentication logic you need (database lookup, LDAP, OAuth, etc.).

**Important:**

- The function must be deployed with the exact name "login"
- The function name "login" is reserved and cannot be called via the normal function endpoint (`/api/funk/login` returns 404)
- The function cannot be deployed as a long-running process (`PROCESS=true` is blocked)
- You are responsible for adding any required environment variables during deployment (e.g., database connection strings, API keys) just like any other function

### Function Contract

The login function receives user credentials and must return a JSON response indicating success or failure.

**Input** (user credentials passed to your function):

```json
{
  "data": {
    "username": "user@example.com",
    "password": "secret123",
    ...any additional fields the user provides
  }
}
```

**Success Response** (when authentication succeeds):

```json
{
  "login": "success",
  "user_id": "user123",
  "claims": {
    "role": "admin", // example
    "department": "engineering", // example
    ...any key-value pairs you return (the server embeds these in the JWT token payload)
  }
}
```

The server encodes the `user_id` and `claims` into a single JWT token string and sends it to the client as `{"token": "<generated token>"}`. The claims are embedded inside the token and can be extracted by the server when validating the token.

**Failure Response** (when authentication fails):

```json
{
  "login": "failure",
  "reason": "invalid credentials"
}
```

**Required Fields:**

- `login`: Must be exactly `"success"` or `"failure"`
- `user_id`: Required when `login` is `"success"` (the server embeds this in the JWT token as the `sub` claim)
- `claims`: Optional object containing any key-value pairs (the server embeds whatever you return here directly into the JWT token payload)
- `reason`: Optional string explaining why login failed (returned to the client in the error response)

**Important:** The response must use these exact field names (`login`, `user_id`, `claims`, `reason`). Any other fields in the response are ignored. To include data in the JWT token, it must be in the `claims` field.

## Usage Examples

### Login Request

`POST /api/auth/login`

**Request Body:**

```json
{
  "data": {
    "username": "user@example.com",
    "password": "secret123"
  }
}
```

**Success Response (200 OK):**

```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Failure Response (401 Unauthorized):**

```json
{
  "error": "authentication failed",
  "reason": "invalid credentials"
}
```

### Calling Functions

Once you have a JWT token, use it to call functions:

`POST /api/funk/{function-name}`

**Headers:**

```
Authorization: Bearer <jwt-token>
Content-Type: application/json
```

**Request Body:**

```json
{
  "data": {
    ...your function-specific input
  }
}
```

**Response:**
The function's JSON output (status 200 OK on success).

**Error Responses:**

- `401 Unauthorized`: Invalid or missing JWT token
- `404 Not Found`: Function not found
- `400 Bad Request`: Invalid request format
- `500 Internal Server Error`: Function execution error

## Example Flow

1. **Deploy login function** with database connection environment variables:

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

2. **User logs in**:

   ```bash
   curl -X POST http://localhost:8080/api/auth/login \
     -H "Content-Type: application/json" \
     -d '{"data": {"username": "user@example.com", "password": "secret123"}}'
   ```

   Response: `{"token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."}`

3. **User calls a function**:
   ```bash
   curl -X POST http://localhost:8080/api/funk/my-function \
     -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
     -H "Content-Type: application/json" \
     -d '{"data": {"input": "value"}}'
   ```

## Notes

- JWT tokens are stateless and validated cryptographically—the server does not store issued tokens
- Function-to-function calls use `INTERNAL_KEY` headers, not JWT tokens
- Management endpoints (deploy, process control, etc.) use API key authentication, not JWT
