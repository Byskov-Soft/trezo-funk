# Design: Deploy Endpoint

## Context

The deploy endpoint needs to accept function binaries and environment variables, validate the input, and store them in PostgreSQL. The endpoint must support idempotent deployments where uploading a function with an existing name replaces the previous version.

## Goals / Non-Goals

### Goals
- Accept multipart form data with binary file and JSON metadata
- Validate request structure using go-playground/validator
- Store binary in database (BYTEA column)
- Support upsert: replace existing function by name
- Transactional consistency: function and environment variables updated atomically
- Request size limits for security (100 MB)

### Non-Goals
- File system storage (binaries go directly to database)
- Binary format validation (accept any binary)
- Function execution or testing (deployment only)
- Version history (replace, don't version)

## Decisions

### Decision: Multipart Form Data
**What**: Use `multipart/form-data` for request body with separate fields for binary and metadata.

**Why**: 
- Standard approach for file uploads
- Allows binary data and JSON metadata in single request
- Built-in Go support via `http.Request.ParseMultipartForm()`

**Alternatives considered**:
- Base64 encoding in JSON: Increases payload size (~33% overhead), less efficient
- Separate endpoints: More complex client interaction, two round trips

### Decision: go-playground/validator
**What**: Use `github.com/go-playground/validator/v10` for struct validation.

**Why**:
- Industry standard for Go validation
- Declarative validation tags
- Good error messages
- Type-safe validation rules

**Alternatives considered**:
- Manual validation: More code, error-prone, harder to maintain
- Custom validation: Reinventing the wheel

### Decision: Upsert by Name
**What**: If function with same name exists, replace it entirely (binary + all env vars).

**Why**:
- Idempotent deployments (safe to retry)
- Simpler than versioning
- Matches common deployment patterns

**Alternatives considered**:
- Versioning: More complex, not needed for MVP
- Error on duplicate: Less convenient, requires delete-then-create workflow

### Decision: Transactional Updates
**What**: Use database transaction to atomically update function and environment variables.

**Why**:
- Ensures consistency: either all updates succeed or none
- Prevents partial updates (function updated but env vars failed)
- Standard database best practice

**Alternatives considered**:
- Separate queries: Risk of partial updates, inconsistent state

### Decision: Request Size Limit (100 MB)
**What**: Limit request body to 100 MB using `http.MaxBytesReader`.

**Why**:
- Security: prevent DoS via large uploads
- Reasonable limit for function binaries
- Can be adjusted via configuration later if needed

**Alternatives considered**:
- No limit: Security risk
- Smaller limit (10 MB): Too restrictive for larger binaries
- Configurable limit: Good future enhancement, but 100 MB is reasonable default

## Risks / Trade-offs

### Risk: Large Binary Storage
**Mitigation**: PostgreSQL BYTEA handles large binaries efficiently. Monitor database size and consider compression if needed.

### Risk: Concurrent Deployments
**Mitigation**: Database unique constraint on function name prevents duplicates. Transaction isolation ensures consistency.

### Risk: Memory Usage
**Mitigation**: Use streaming where possible, but multipart parsing requires full body in memory. 100 MB limit prevents excessive memory usage.

## Migration Plan

No migration needed - this is a new feature. Existing functions in database are unaffected.

## Open Questions

- Should we validate binary format (e.g., ensure it's a valid executable)? **Decision**: No for MVP, accept any binary.
- Should we support partial environment variable updates? **Decision**: No, replace all env vars on upsert.
- Should we return the function ID in response? **Decision**: Yes, return created/updated function metadata.

