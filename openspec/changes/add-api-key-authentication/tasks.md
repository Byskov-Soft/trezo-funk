# Implementation Tasks

## 1. Configuration

- [x] 1.1 Add `APIKey` field to `Config` struct
- [x] 1.2 Add `DisableAuth` field to `Config` struct
- [x] 1.3 Update `Load()` to read `API_KEY` and `DISABLE_AUTH` environment variables
- [x] 1.4 Update `Validate()` to require `API_KEY` when `DisableAuth` is false
- [x] 1.5 Update config tests to cover new fields and validation

## 2. Authentication Middleware

- [x] 2.1 Create `internal/server/middleware/` directory
- [x] 2.2 Implement `RequireAPIKey()` middleware function
- [x] 2.3 Handle missing `Authorization` header (401 Unauthorized)
- [x] 2.4 Handle invalid `Authorization` format (401 Unauthorized)
- [x] 2.5 Handle incorrect API key (401 Unauthorized)
- [x] 2.6 Allow requests through when `DisableAuth` is true
- [x] 2.7 Write unit tests for authentication middleware

## 3. CORS Middleware

- [x] 3.1 Add `github.com/go-chi/cors` dependency
- [x] 3.2 Implement CORS middleware configuration
- [x] 3.3 Add `CORS_ALLOWED_ORIGINS` environment variable (optional, defaults to `*` for development)
- [x] 3.4 Configure allowed methods (GET, POST, DELETE, OPTIONS)
- [x] 3.5 Configure allowed headers (Authorization, Content-Type)

## 4. Router Integration

- [x] 4.1 Update `RegisterRoutes()` to accept `*Config` parameter
- [x] 4.2 Update `Server` struct to store config
- [x] 4.3 Apply CORS middleware globally
- [x] 4.4 Group protected routes under authentication middleware
- [x] 4.5 Keep `/health` endpoint public (no authentication)

## 5. Test Updates

- [x] 5.1 Update all API handler tests to set `DISABLE_AUTH=true` or provide valid API key
- [x] 5.2 Add authentication tests to verify protected endpoints reject unauthenticated requests
- [x] 5.3 Add authentication tests to verify valid API key allows access
- [x] 5.4 Add authentication tests to verify `DISABLE_AUTH=true` bypasses authentication
- [x] 5.5 Update E2E tests to include authentication

## 6. Documentation

- [x] 6.1 Create `.env.example` with `API_KEY` placeholder
- [x] 6.2 Update `README.md` with authentication setup instructions
- [x] 6.3 Document API key generation (`openssl rand -hex 32`)
- [x] 6.4 Document DigitalOcean deployment with environment variables
- [x] 6.5 Document `DISABLE_AUTH=true` for testing
- [x] 6.6 Update `ENV_CONFIG.md` with new environment variables

## 7. Security Best Practices

- [x] 7.1 Add `.env` to `.gitignore` (if not already present)
- [x] 7.2 Ensure API key is never logged
- [x] 7.3 Document that `DISABLE_AUTH` should never be used in production
