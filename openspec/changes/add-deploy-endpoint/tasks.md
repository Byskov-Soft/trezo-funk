## 1. Dependencies

- [ ] 1.1 Add `go-playground/validator` dependency to `go.mod`
- [ ] 1.2 Run `go mod tidy` to update dependencies

## 2. Request Structure

- [ ] 2.1 Create request struct in `internal/server/handlers/deploy.go` with fields:
  - `Name` (string, required, validated)
  - `Description` (string, optional)
  - `Binary` (multipart file)
  - `EnvVars` (map[string]string, from JSON)
- [ ] 2.2 Add validation tags using `go-playground/validator`:
  - `Name`: required, min length, max length
  - Validate env var keys/values format if needed
- [ ] 2.3 Create response struct for success/error responses

## 3. Handler Implementation

- [ ] 3.1 Create `Deploy()` handler function in `internal/server/handlers/deploy.go`
- [ ] 3.2 Implement request size limiting (100 MB) using `http.MaxBytesReader`
- [ ] 3.3 Parse multipart form data
- [ ] 3.4 Extract binary file from form
- [ ] 3.5 Extract and parse environment variables JSON
- [ ] 3.6 Validate request struct using validator
- [ ] 3.7 Call database upsert function
- [ ] 3.8 Return appropriate HTTP responses (201 Created, 400 Bad Request, 500 Internal Server Error)
- [ ] 3.9 Add proper error handling and logging

## 4. Database Operations

- [ ] 4.1 Create `UpsertFunction()` function in `internal/database/` package
- [ ] 4.2 Implement transaction logic:
  - Begin transaction
  - Check if function exists by name
  - If exists: update function record (binary, updated_at)
  - If exists: delete all existing environment variables
  - If not exists: insert new function record
  - Insert new environment variables
  - Commit transaction
- [ ] 4.3 Handle rollback on errors
- [ ] 4.4 Return function ID and metadata
- [ ] 4.5 Add proper error handling

## 5. Route Registration

- [ ] 5.1 Add POST `/api/deploy` route to `internal/server/router.go`
- [ ] 5.2 Wire handler with database dependency

## 6. Testing

- [ ] 6.1 Write unit tests for request validation
- [ ] 6.2 Write unit tests for handler (multipart parsing, error cases)
- [ ] 6.3 Write integration tests for database upsert operations
- [ ] 6.4 Write integration tests for full endpoint (happy path and error cases)
- [ ] 6.5 Test concurrent deployments of same function name
- [ ] 6.6 Test request size limit enforcement

## 7. Documentation

- [ ] 7.1 Add GoDoc comments to handler function
- [ ] 7.2 Add GoDoc comments to database functions
- [ ] 7.3 Document request/response format in code comments

