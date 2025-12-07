# Change: Add Sign-Up Endpoint

## Why

Users need a public sign-up endpoint to register new accounts. Similar to the existing login endpoint, this allows developers to deploy a custom "sign-up" function that handles user registration logic. The sign-up function should have no restrictions on its response format, allowing maximum flexibility for different registration workflows.

## What Changes

- Refactor `Login` handler to extract common request parsing and error handling logic into reusable helper functions
- Add new public endpoint `POST /api/auth/sign-up` that executes the "sign-up" function
- Reserve the function name "sign-up" (block direct execution via `/api/funk/sign-up`)
- Ensure sign-up function has no response format restrictions (unlike login which has specific requirements)
- Add deployment restrictions to prevent sign-up function from being deployed as a process

## Impact

- Affected specs: `http-api`
- Affected code:
  - `internal/server/router.go` - Add new route
  - `internal/server/api/auth.go` - Refactor Login handler and add SignUp handler with shared helpers
  - `internal/server/service/deployer/deployer.go` - Add sign-up validation
  - Tests for refactored helpers, new endpoint, and reserved name handling
