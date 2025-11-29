# Change: Add API Key Authentication

## Why

The application currently has no authentication, allowing anyone with network access to deploy, execute, and delete functions. This poses a security risk for production deployments. Since Trezo Funk will be used as a backend for a single frontend application, a simple API key authentication mechanism provides adequate security without unnecessary complexity.

## What Changes

- Add `API_KEY` configuration option (environment variable)
- Add `DISABLE_AUTH` configuration option for testing environments
- Create authentication middleware to validate API key in `Authorization: Bearer <key>` header
- Protect all `/api/*` endpoints (except `/health`) with authentication middleware
- Add CORS middleware configuration for frontend integration
- Update configuration validation to require API key when authentication is enabled
- Add tests for authentication middleware (success, failure, disabled scenarios)
- Document API key generation and DigitalOcean deployment setup

## Impact

- **Affected specs**: `http-api`, `application-configuration`
- **Affected code**:
  - `internal/config/config.go` - Add API key and auth disable configuration
  - `internal/server/middleware/auth.go` - New authentication middleware
  - `internal/server/middleware/cors.go` - New CORS middleware
  - `internal/server/router.go` - Apply authentication to protected routes
  - `internal/server/server.go` - Pass config to router
  - All API handler tests - Update to include/bypass authentication
- **Breaking change**: Existing clients must include `Authorization` header (or set `DISABLE_AUTH=true` for testing)
