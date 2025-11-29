# Design: API Key Authentication

## Context

Trezo Funk is a serverless function execution framework that will be deployed as a backend for a single frontend application. The system needs authentication to prevent unauthorized access to function deployment, execution, and deletion operations. The deployment target is DigitalOcean, which does not have a native secrets management service.

## Goals

- Provide simple, effective authentication for API endpoints
- Support testing environments where authentication can be disabled
- Minimize implementation complexity (single API key, no database)
- Follow security best practices for secret management
- Integrate seamlessly with DigitalOcean deployment

## Non-Goals

- Multi-user authentication (not needed for single frontend use case)
- Multiple API keys with different permissions (overkill for current needs)
- OAuth2/OIDC integration (unnecessary complexity)
- API key rotation automation (manual rotation is sufficient)
- Rate limiting (can be added later if needed)

## Decisions

### Decision 1: Single API Key via Environment Variable

**Choice**: Store a single API key in the `API_KEY` environment variable, validated on every request.

**Rationale**:

- Matches the single frontend + single backend use case
- No database queries needed (stateless validation)
- Simple to deploy on DigitalOcean (App Platform or Droplet)
- Easy to rotate (update environment variable and restart)
- Follows existing configuration pattern (environment variables)

**Alternatives considered**:

- **Multiple keys in database**: Rejected - adds complexity without benefit for single frontend use case
- **JWT tokens**: Rejected - requires additional authentication endpoint and token management
- **Docker secrets**: Rejected - DigitalOcean doesn't have native secrets management, environment variables are simpler

### Decision 2: Disable Authentication for Testing

**Choice**: Add `DISABLE_AUTH` environment variable that completely bypasses authentication when set to `true`.

**Rationale**:

- Simplifies test setup (no need to inject API keys in every test)
- Allows running existing tests without modification
- Explicit opt-in (must be set to `true`, not just present)
- Clearly documented as testing-only feature

**Alternatives considered**:

- **Always require authentication**: Rejected - makes testing more complex and brittle
- **Special test API key**: Rejected - still requires injecting key in all tests
- **Mock middleware**: Rejected - requires test-specific code paths

### Decision 3: Bearer Token Format

**Choice**: Use standard `Authorization: Bearer <key>` header format.

**Rationale**:

- Industry standard (RFC 6750)
- Supported by all HTTP clients
- Clear separation between auth scheme and credential
- Easy to implement and validate

**Alternatives considered**:

- **Custom header** (e.g., `X-API-Key`): Rejected - non-standard, less familiar
- **Query parameter**: Rejected - appears in logs, less secure
- **Basic auth**: Rejected - implies username/password, not appropriate for API keys

### Decision 4: Middleware-Based Implementation

**Choice**: Implement authentication as Chi middleware that wraps protected routes.

**Rationale**:

- Separation of concerns (authentication logic separate from handlers)
- Reusable across all protected endpoints
- Easy to test in isolation
- Follows Chi router patterns
- Can be composed with other middleware (CORS, logging)

**Alternatives considered**:

- **Handler-level checks**: Rejected - duplicates code, easy to forget
- **Decorator pattern**: Rejected - less idiomatic in Go
- **Global middleware**: Rejected - need to exclude `/health` endpoint

### Decision 5: CORS Configuration

**Choice**: Add CORS middleware with configurable allowed origins, defaulting to `*` for development.

**Rationale**:

- Frontend needs to make cross-origin requests
- Configurable for production (restrict to frontend domain)
- Permissive default for development (no CORS errors during local dev)
- Standard Chi CORS middleware available

## Implementation Details

### Configuration Structure

```go
type Config struct {
    Server      ServerConfig
    Database    DatabaseConfig
    Auth        AuthConfig  // New
}

type AuthConfig struct {
    APIKey      string
    DisableAuth bool
}
```

### Middleware Flow

```
Request → CORS → Logger → RequestID → Auth → Handler
                                       ↓
                                  (if DisableAuth=true, skip validation)
                                  (else, validate Bearer token)
```

### Protected vs Public Routes

**Public** (no authentication):

- `GET /health`

**Protected** (require authentication):

- `GET /api/test`
- `POST /api/deploy`
- `POST /api/funk/{function-name}`
- `DELETE /api/funk/{function-name}`

### Error Responses

All authentication failures return:

- Status: `401 Unauthorized`
- Body: `{"error": "unauthorized"}`
- No details about failure reason (security best practice)

## Security Considerations

### API Key Format

- Recommended generation: `openssl rand -hex 32` (64 characters)
- Minimum length: 32 characters (enforced in validation)
- No special format required (any string works)

### Secret Storage

**Development**:

- Store in `.env` file (gitignored)
- Provide `.env.example` with placeholder

**Production (DigitalOcean)**:

- App Platform: Set as SECRET type environment variable in UI
- Droplet: Export in shell environment or `/etc/environment`
- Never commit actual keys to git

### Logging

- Never log the API key value
- Log authentication failures (without key details)
- Include request ID for correlation

### DISABLE_AUTH Safety

- Only accepts exact string `"true"` (case-sensitive)
- Document prominently as testing-only
- Log warning on startup if enabled
- Consider rejecting in production builds (future enhancement)

## Migration Plan

### Phase 1: Implementation

1. Add configuration fields
2. Implement middleware
3. Update router to apply middleware
4. Update tests to set `DISABLE_AUTH=true`

### Phase 2: Testing

1. Run existing test suite with `DISABLE_AUTH=true`
2. Add authentication-specific tests
3. Test with real API key in E2E tests

### Phase 3: Documentation

1. Update README with setup instructions
2. Create `.env.example`
3. Document DigitalOcean deployment
4. Add security best practices

### Phase 4: Deployment

1. Generate production API key
2. Set in DigitalOcean environment
3. Update frontend to include `Authorization` header
4. Deploy and verify

### Rollback Plan

If authentication causes issues:

1. Set `DISABLE_AUTH=true` in production
2. Investigate and fix issues
3. Re-enable authentication

## Risks and Mitigations

### Risk: API Key Exposed in Frontend Code

**Mitigation**:

- Document that key will be visible in frontend bundle
- Rely on CORS to restrict usage to frontend origin
- For higher security, consider adding user authentication layer (future)

### Risk: DISABLE_AUTH Left Enabled in Production

**Mitigation**:

- Log warning on startup if enabled
- Document clearly as testing-only
- Consider build-time check (future enhancement)

### Risk: Key Rotation Causes Downtime

**Mitigation**:

- Document rotation process (update backend, then frontend)
- Consider supporting multiple keys (future enhancement)
- Keep rotation window short

### Risk: Forgotten to Add Auth to New Endpoints

**Mitigation**:

- All `/api/*` routes grouped under auth middleware
- Document pattern in code comments
- Add test that verifies all API routes are protected

## Open Questions

None - design is straightforward for the current use case.

## Future Enhancements

These are explicitly out of scope for this change but may be considered later:

1. **Multiple API keys** - If multiple clients need different keys
2. **Key scopes/permissions** - Different keys for deploy vs execute
3. **Rate limiting** - Prevent abuse
4. **Audit logging** - Track all authenticated requests
5. **Key rotation automation** - Automatic key refresh
6. **User authentication** - If frontend needs per-user access control
