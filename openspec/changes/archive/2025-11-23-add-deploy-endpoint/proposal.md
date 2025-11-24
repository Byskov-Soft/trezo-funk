# Change: Add Deploy Endpoint

## Why

The application needs a way to deploy function binaries to the database. This endpoint will allow users to upload function executables along with their environment variables, enabling the serverless function execution framework to store and later retrieve functions for execution. The endpoint must support replacing existing functions by name, ensuring idempotent deployments.

## What Changes

- Add POST `/api/deploy` endpoint that accepts multipart form data containing a function binary and environment variables
- Create request struct with validation using `go-playground/validator`
- Implement database operations to store/update function binaries and environment variables
- Support upsert behavior: if a function with the same name exists, replace it (including all associated environment variables)
- Add request size limits (100 MB) for security
- Store binary data in PostgreSQL BYTEA column (not to filesystem)

## Impact

- Affected specs: `http-api` (new endpoint requirement), `database-schema` (upsert operations requirement)
- Affected code:
  - `internal/server/router.go` (register new route)
  - `internal/server/handlers/deploy.go` (new handler file)
  - `internal/database/` (new functions for upsert operations)
  - `go.mod` (add `go-playground/validator` dependency)
