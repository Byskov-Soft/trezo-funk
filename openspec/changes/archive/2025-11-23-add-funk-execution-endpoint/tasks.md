## 1. Database Query Functions

- [x] 1.1 Add `GetFunctionMetadata(ctx, name)` function to retrieve function ID and updated_at timestamp by name
- [x] 1.2 Add `GetFunctionBinary(ctx, id)` function to retrieve binary data by function ID
- [x] 1.3 Add `GetFunctionEnvVars(ctx, id)` function to retrieve all environment variables for a function

## 2. Funk Handler Implementation

- [x] 2.1 Create `internal/server/handlers/funk.go` file
- [x] 2.2 Implement handler function that extracts function name from URL path parameter
- [x] 2.3 Query database for function metadata (ID and updated_at)
- [x] 2.4 Check if cached binary file exists at `/tmp/trezo-funk/<id>-<update-time>`
- [x] 2.5 If binary doesn't exist, fetch from database and write to filesystem
- [x] 2.6 Read request body (text/JSON) as payload and write to `/tmp/trezo-funk/<id>-<update-time>.json`
- [x] 2.7 Retrieve environment variables from database
- [x] 2.8 Execute binary with environment variables set (using os/exec.Command with Env field)
- [x] 2.9 Pass JSON file path `/tmp/trezo-funk/<id>-<update-time>.json` as first command-line argument to binary
- [x] 2.10 Capture STDOUT output from binary execution using exec.Cmd.Output() or exec.Cmd.CombinedOutput()
- [x] 2.11 Return captured STDOUT in response body with appropriate Content-Type
- [x] 2.12 Defer cleanup of old binary files (keep only latest) after response is sent
- [x] 2.13 Handle function not found (404) and execution errors (500)

## 3. Route Registration

- [x] 3.1 Add POST route `/api/funk/{function-name}` to router.go using Chi's URL parameter syntax
- [x] 3.2 Wire handler with database dependency

## 4. Error Handling

- [x] 4.1 Handle function not found (404) when querying by name
- [x] 4.2 Handle database errors (500)
- [x] 4.3 Handle file system errors (500)
- [x] 4.4 Handle binary execution errors (500)
- [x] 4.5 Return appropriate JSON error responses

## 5. Binary Cleanup

- [x] 5.1 Implement cleanup function to remove old binary files for a function (keep only latest)
- [x] 5.2 Defer cleanup execution after HTTP response is sent
- [x] 5.3 Cleanup should identify binaries by function ID pattern and keep only the one with latest update time

## 6. Testing

- [x] 6.1 Test handler with existing function name
- [x] 6.2 Test handler with non-existent function name (404)
- [x] 6.3 Test binary caching (verify file created and reused)
- [x] 6.4 Test binary refresh when function updated (new update time)
- [x] 6.5 Test environment variable injection
- [x] 6.6 Test payload file creation from POST request body
- [x] 6.7 Test JSON file path is passed as argument to binary
- [x] 6.8 Test STDOUT output capture and return in response
- [x] 6.9 Test old binary cleanup (verify only latest is kept)
- [x] 6.10 Test cleanup happens after response is sent

