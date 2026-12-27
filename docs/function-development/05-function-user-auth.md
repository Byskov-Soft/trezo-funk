# Function :: Sign-in and Login

**Authentication functions** handle user authentication at fixed endpoints.

- `/api/auth/sign-up` - Handles user registration
- `/api/auth/login` - Handles user login

**Note:**

- The function names are reserved, meaning that you cannot use them for the regular `/api/funk/{function-name}` end-point.
- These end-points are public and require no security tokens

## Login Function

### How to Call

**Endpoint:** `POST /api/auth/login` (fixed URL, not function name)

**Request Format:** `application/json`

**Request Body:**

- `{"data": {"username": "...", "password": "..."}}`

**Response:** Server returns JWT token on success, 401 on failure.

### Implementing the Function

Deploy function with reserved name `auth-login`. Server is agnostic about implementation.

**Function must return:**

- `{"login": "success", "user_id": "...", "claims": {...}}` - Server issues JWT token on success
- `{"login": "failure"}` - Server returns 401 (no token issued)

The function must exit with code `0` in both cases. Exit codes 100-199 answer with the matching [4XX status](01-cheat-sheet.md#exit-codes) and the function's own output; other exit codes are server errors.

### Execution Flow

![Function User Auth Login Flow](diagrams/function-user-auth-login.svg)

## Sign-Up Function

### How to Call

**Endpoint:** `POST /api/auth/sign-up` (fixed URL, not function name)

**Request Format:** `application/json`

**Request Body:**

- `{"data": {"username": "...", "email": "...", ...}}`

**Response:** Server returns function output directly (any JSON structure).

### Implementing the Function

Deploy function with reserved name `auth-sign-up`. Receives registration data, returns any JSON structure.

**Function can return:**

- Any JSON structure - server returns it directly to client.

### Execution Flow

![Function User Auth Sign-Up Flow](diagrams/function-user-auth-sign-up.svg)

