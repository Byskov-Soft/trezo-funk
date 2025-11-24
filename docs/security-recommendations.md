# Security Recommendations

This document outlines practical security measures for the trezo-funk serverless function execution framework. These recommendations focus on "good enough" security - proper safety measures without excessive paranoia, suitable for containerized deployments.

## Current Security Posture

The system is designed to run in isolated Docker containers where the worst-case scenario is container corruption. This provides a reasonable security boundary for development and production use.

## Recommended Security Measures

### 1. API Authentication

**Priority: High**

- Add authentication middleware to protect `/api/deploy` and `/api/funk/*` endpoints
- Options:
  - API key authentication (simple, suitable for service-to-service)
  - JWT tokens (more flexible, supports multiple clients)
  - Basic auth (minimal, suitable for internal services)
- Recommendation: Start with API key authentication, upgrade to JWT if multi-tenant support is needed

### 2. Function Name Enumeration Prevention

**Priority: Medium**

- Function names should not be easily guessable
- Consider:
  - Requiring function names to be UUIDs or include random components
  - Rate limiting on function execution endpoints
  - Logging failed execution attempts for monitoring

### 3. Environment Variable Security

**Priority: High**

- **Do not store secrets in the database** - environment variables stored in the `environment` table are accessible to all functions
- Recommended approach:
  - Store only non-sensitive configuration in database (e.g., service URLs, feature flags)
  - Inject secrets at runtime via:
    - Container environment variables (set at container start)
    - External secret management (Vault, AWS Secrets Manager, etc.)
    - Kubernetes secrets (if running on K8s)
- If secrets must be in database, encrypt them at rest and in transit

### 4. Request Size Limits

**Priority: Medium**

- Already implemented: 100 MB limit on `/api/deploy`
- Consider: Similar limit on `/api/funk/*` request body to prevent resource exhaustion
- Recommendation: 10-50 MB for function execution payloads (smaller than deploy limit)

### 5. Rate Limiting

**Priority: Medium**

- Implement rate limiting to prevent:
  - Function execution DoS (resource exhaustion)
  - Brute force function name enumeration
  - Excessive binary uploads
- Options:
  - Per-IP rate limiting (simple)
  - Per-authenticated-user rate limiting (better)
  - Token bucket algorithm (flexible)
- Recommendation: Start with per-IP rate limiting, 100 requests/minute per endpoint

### 6. Function Execution Isolation

**Priority: Low (if containerized)**

- Current: Functions execute in the same process/container
- If stronger isolation needed:
  - Run functions in separate containers (Firecracker, gVisor)
  - Use Linux namespaces/cgroups for resource limits
  - Sandbox execution (seccomp, AppArmor)
- Recommendation: Container isolation is sufficient for most use cases

### 7. Input Validation

**Priority: High**

- Validate function names (already done: 1-255 chars)
- Validate JSON payloads before writing to filesystem
- Sanitize file paths to prevent directory traversal
- Recommendation: Add JSON schema validation for function payloads if structured data is expected

### 8. Logging and Monitoring

**Priority: Medium**

- Log all function deployments (who, what, when)
- Log function executions (function name, success/failure, execution time)
- Monitor for:
  - Unusual execution patterns
  - Failed authentication attempts
  - Resource usage spikes
- Recommendation: Structured logging (JSON) for easy parsing and alerting

### 9. Binary Validation

**Priority: Low**

- Consider validating uploaded binaries:
  - File type verification (ensure it's actually an executable)
  - Size limits (prevent extremely large binaries)
  - Checksum verification (optional, for integrity)
- Recommendation: File type verification is sufficient for most cases

### 10. Network Security

**Priority: High**

- Restrict container network access:
  - Use Docker network policies to limit outbound connections
  - Only allow connections to explicitly configured services
  - Block access to internal networks (e.g., 10.0.0.0/8, 172.16.0.0/12)
- If functions need external access, use allowlists, not blocklists

## Implementation Priority

1. **Phase 1 (Essential)**: API authentication, environment variable security practices
2. **Phase 2 (Important)**: Rate limiting, request size limits on execution endpoint
3. **Phase 3 (Nice to have)**: Enhanced logging, binary validation, network policies

## Security Assumptions

- Container isolation is trusted (container compromise is acceptable risk)
- Network is restricted (functions can't reach unauthorized services)
- Secrets are not stored in database environment variables
- Function names are not publicly known or easily guessable
- API access is authenticated (to be implemented)

## Threat Model

**Accepted Risks:**

- Container corruption (acceptable due to isolation)
- Resource exhaustion (mitigated by rate limiting and size limits)
- Function name enumeration (mitigated by authentication and rate limiting)

**Not Addressed (by design):**

- Multi-tenant isolation (single container, single database)
- Advanced sandboxing (container isolation is sufficient)
- Secret rotation (handled by external secret management)

## Notes

- These recommendations are practical and implementable
- Security should be layered: authentication + rate limiting + input validation
- Start with Phase 1, add Phase 2/3 as needed based on threat assessment
- Review and update this document as the system evolves
