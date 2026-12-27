# Implementation Cheat Sheet

Quick reference for implementing functions and processes in **trezo-funk**.

## Function Types Quick Reference

| Type              | Meta Type                  | Endpoint                         | Auth                     | Input                      | Output                              | Callable By                            | Special                                                                                           |
| ----------------- | -------------------------- | -------------------------------- | ------------------------ | -------------------------- | ----------------------------------- | -------------------------------------- | ------------------------------------------------------------------------------------------------- |
| Default Function  | `META_TYPE=default`        | `POST /api/funk/{name}`          | JWT token                | JSON file (first arg)      | SRV_JSON_OUT file                   | External clients, functions, processes | Persist files via `POST /api/files`; clients list/download by id (see [upload/download](04-function-upload-download.md)) |
| Internal Function | `META_TYPE=internal`       | `POST /api/funk/{name}`          | INTERNAL_KEY header only | JSON file (first arg)      | SRV_JSON_OUT file                   | Functions, processes only              | Blocks JWT auth; pass `tenant_id` when calling `POST /api/files` |
| Upload Handler    | `META_TYPE=upload-handler` | `POST /api/upload` (fixed)       | JWT token                | File path (first arg)      | SRV_JSON_OUT (sync) or none (async) | External clients                       | Persists file first (`description` + `short_name`); `META_RUN_METHOD=sync\|async` |
| Login Function    | `META_TYPE=default`        | `POST /api/auth/login` (fixed)   | None (public)            | JSON file (first arg)      | SRV_JSON_OUT file                   | External clients                       | Reserved name 'auth-login', returns `{"login": "success\|failure", "user_id": "...", "claims": {...}}` |
| Sign-Up Function  | `META_TYPE=default`        | `POST /api/auth/sign-up` (fixed) | None (public)            | JSON file (first arg)      | SRV_JSON_OUT file                   | External clients                       | Reserved name 'auth-sign-up', returns any JSON                                                    |
| Process           | `META_TYPE=process`        | ` N/A` (not callable)            | N/A                      | Environment variables only | N/A                                 | Auto-starts on deploy                  | Long-running, auto-restarts, scheduler managed                                                    |
| File persist      | n/a (built-in)             | `POST /api/files`                | INTERNAL_KEY             | Multipart file             | `{id, filename}`                    | Functions, processes                   | Requires `tenant_id`, `description`, `short_name`                                                 |
| File list         | n/a (built-in)             | `GET /api/download/list`         | JWT token                | —                          | `{max_kb, used_kb, files:[{id, created_at, description, filename, size_kb}]}` | External clients                       | Tenant-filtered                                                                                   |
| File download     | n/a (built-in)             | `GET /api/download/{id}`         | JWT token                | File id in URL             | File bytes (`attachment`)           | External clients                       | 404 if missing or other tenant                                                                    |

## Server Environment Variables

These are automatically injected at execution time (not stored in database):

| Variable         | Description                                 | Required            | Usage                                                                 |
| ---------------- | ------------------------------------------- | ------------------- | --------------------------------------------------------------------- |
| SRV_JSON_OUT     | Path where function must write JSON output  | Yes (for functions) | Write response JSON to this file path                                 |
| SRV_INTERNAL_KEY | 64-char hex key for calling other functions | No                  | Use in INTERNAL_KEY header: `INTERNAL_KEY=$SRV_INTERNAL_KEY`          |
| SRV_USER_ID      | User ID (tenant ID) from JWT authentication | No                  | Available when function called with JWT authentication                |
| SRV_PROTOCOL     | Server protocol (http/https)                | No                  | Build URLs: `${SRV_PROTOCOL}://localhost:${SRV_PORT}/`api/funk/{name} |
| SRV_PORT         | Server port (default 8080)                  | No                  | Build URLs: `${SRV_PROTOCOL}://localhost:${SRV_PORT}/`api/funk/{name} |
| SRV_FILES_DIR    | Shared files directory (default `/files`)   | No                  | Temp files here; persist via `POST /api/files` (see [upload/download](04-function-upload-download.md)) |

## Deployment

**Endpoint:** `POST /api/deploy`

**Format:** `multipart/form-data`

**Auth:** API key in `Authorization: Bearer <api-key>` header

**Required fields:**

- `name`: Function name (1-255 chars)
- `file`: Compiled binary

**Optional fields:**

- `description`: Function description
- `env`: JSON object with environment variables (include `META_TYPE`)

**Note:** Deploying same name updates existing function (replaces binary and env vars).

## Function Execution Model

**Input:** JSON file path passed as first command-line argument

**Output:** Write JSON response to file path in `SRV_JSON_OUT` environment variable

**Environment:** All variables (deployment + server) available as environment variables

### Exit Codes

The exit code decides the HTTP status of functions and synchronous upload handlers.

| Exit code | HTTP status | Response body                                        |
| --------- | ----------- | ---------------------------------------------------- |
| 0         | 200         | The output file                                      |
| 100-199   | 400-499     | The output file, or the status text if there is none |
| Any other | 500         | The output file, or a generic error if there is none |

The status is the exit code plus 300: exit with 101 for `401`, 109 for `409`, 122 for `422`. An exit status has only 8 bits, so `exit(401)` does not work. A timeout answers `408`.

## Function-to-Function Calls

**Endpoint:** `POST /api/funk/{function-name}`

**Auth:** `INTERNAL_KEY` header with value from `SRV_INTERNAL_KEY`

**Request:** JSON body with `{"data": {...}}` wrapper

**URL:** `${SRV_PROTOCOL}://localhost:${SRV_PORT}/api/funk/{name}`

**Patterns:**

- **Invoke-and-forget:** Fire request, don't wait for response
- **Call-and-wait:** Wait for response when you need return value

**Recommendation:** Use **internal functions** as targets (more secure, prevents confusion).

## Process Management

**Auto-start:** Processes start automatically on deployment

**Scheduler:** Checks health every 30 seconds, auto-restarts on crash

**Restart limit:** `MAX_PROCESS_TRY` (default: 10), then disabled

**Lifecycle endpoints:**

- `POST /api/process/{name}/stop` - Stop (scheduler will restart on next tick)
- `POST /api/process/{name}/start` - Start manually (cannot start disabled process)
- `POST /api/process/{name}/enable` - Enable (allows scheduler management)
- `POST /api/process/{name}/disable` - Disable (prevents scheduler management)

## Special Functions

**Login:** Deploy with name `auth-login`, returns `{"login": "success|failure", "user_id": "...", "claims": {...}}`

**Sign-Up:** Deploy with name `auth-sign-up`, returns any JSON structure

**Upload Handler:** Set `META_RUN_METHOD=sync|async` (default: sync)
