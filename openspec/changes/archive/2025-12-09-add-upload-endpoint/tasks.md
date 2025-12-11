## 1. Upload Handler Implementation

- [x] 1.1 Create `internal/server/api/upload.go` file
- [x] 1.2 Implement handler function that accepts multipart/form-data
- [x] 1.3 Extract `file` and `handler` form fields from request
- [x] 1.4 Extract optional `RUN_METHOD` form field (default to "sync" if not provided)
- [x] 1.5 Validate JWT authentication (require user JWT, not API key)
- [x] 1.6 Query database to check if handler function exists
- [x] 1.7 Return error (400 Bad Request) if handler function doesn't exist (before accepting upload)
- [x] 1.8 Ensure `/uploads` directory exists (create if needed)
- [x] 1.9 Save uploaded file to `/uploads/<original-filename>` (preserve original filename)
- [x] 1.11 Handle file save errors (500 Internal Server Error)

## 2. Handler Function Execution

- [x] 2.1 If RUN_METHOD is "async", return success response immediately after file save
- [x] 2.2 If RUN_METHOD is "sync", execute handler function with file path as argument
- [x] 2.3 For sync mode, use existing function runner to execute handler
- [x] 2.4 Pass file path as JSON payload: `{ "data": { "file_path": "/uploads/..." } }`
- [x] 2.5 For async mode, execute handler in background goroutine
- [x] 2.6 Return appropriate response based on RUN_METHOD and execution result

## 3. Response Formatting

- [x] 3.1 For async mode success: return `{ "status": "success" }` with 200 OK
- [x] 3.2 For async mode error: return `{ "status": "error", "message": "..." }` with appropriate status code
- [x] 3.3 For sync mode: return handler function output (same as funk endpoint)
- [x] 3.4 Handle execution errors appropriately (404 for function not found, 500 for execution errors)

## 4. Route Registration

- [x] 4.1 Add POST route `/api/upload` to `internal/server/router.go`
- [x] 4.2 Register route in protected group (requires JWT authentication)
- [x] 4.3 Wire handler with database, JWT manager, and function runner dependencies

## 5. File Cleanup Scheduler

- [x] 5.1 Add file cleanup method to scheduler service
- [x] 5.2 Implement cleanup logic that scans `/uploads` directory
- [x] 5.3 Check filesystem modification time (mtime) for each file using `os.Stat()`
- [x] 5.4 Compare file mtime against current time to determine age
- [x] 5.5 Delete files that are older than 1 minute (60 seconds) based on mtime comparison
- [x] 5.6 Use filesystem mtime (not filename date prefix) for accurate age determination
- [x] 5.7 Add second ticker (90 seconds) to scheduler run loop
- [x] 5.8 Ensure cleanup tick doesn't conflict with process check tick (30 seconds)
- [x] 5.9 Handle cleanup errors gracefully (log but don't stop scheduler)
- [x] 5.10 Test that both ticks run independently without interference

## 6. Testing

- [x] 6.1 Add unit tests for upload handler (multipart parsing, validation)
- [x] 6.2 Add unit tests for file cleanup scheduler logic
- [x] 6.3 Add integration tests for upload endpoint (with real database)
- [x] 6.4 Test sync and async execution modes
- [x] 6.5 Test file cleanup scheduler with test files
- [x] 6.6 Test JWT authentication requirement
- [x] 6.7 Test error cases (function not found, file save errors, execution errors)

