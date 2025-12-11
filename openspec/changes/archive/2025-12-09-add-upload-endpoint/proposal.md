# Change: Add File Upload Endpoint

## Why

The application needs to support file uploads that can be processed by deployed handler functions. This enables use cases such as image processing, document parsing, data import, and other file-based workflows. The upload endpoint will accept files, store them in a dedicated uploads directory with date prefixes for cleanup, and invoke handler functions to process the uploaded files.

## What Changes

- Add POST `/api/upload` endpoint that accepts multipart/form-data with file and handler function name
- Validate that handler function exists before accepting upload (return error if function doesn't exist)
- Store uploaded files in `/uploads` directory using original filename
- Support `RUN_METHOD` parameter (sync|async) to control whether to wait for handler function response
- Require JWT authentication for upload endpoint (user authentication, not API key)
- For async mode: return `{ status: "success" }` or `{ status: "error", message: "..." }` immediately after upload
- For sync mode: wait for handler function execution and return its output
- Add file cleanup scheduler tick that runs every 90 seconds to delete files older than 1 minute
- File age determination uses filesystem modification time (mtime) for accurate second-level precision
- Ensure cleanup tick doesn't conflict with process check tick (30 seconds)

## Impact

- Affected specs: `http-api` (new upload endpoint requirement), `golang-application` (scheduler modification for file cleanup)
- Affected code:
  - `internal/server/router.go` (register new upload route)
  - `internal/server/api/upload.go` (new handler file)
  - `internal/server/service/scheduler/scheduler.go` (add file cleanup tick)
  - File system operations in `/uploads/` directory (docker volume)
