# Function :: Upload and Download

User files are stored per tenant with a size quota. Two write paths feed the same table:

- **User upload:** `POST /api/upload` (JWT) persists the file, then runs an upload-handler function
- **Function persist:** `POST /api/files` (`INTERNAL_KEY`) so functions can store a file for a tenant

Clients list with `GET /api/download/list` and fetch bytes with `GET /api/download/{id}`. The UI shows `description`; on-disk names include tenant id and are not shown to users.

Downloads are built into the server and are not a function type: do not write a function to serve files.

Unregistered files left in `SRV_FILES_DIR` (temp artifacts) are still deleted after a few minutes. Rows in `user_file` are kept until quota eviction.

## Quota

| Variable | Default | Meaning |
|----------|---------|---------|
| `USER_UPLOAD_MB` | 10 | Soft keep-limit per tenant |
| `UPLOAD_GRACE_MB` | 2 | Extra room (overdraft) before oldest files are deleted |

Hard cap is `USER_UPLOAD_MB + UPLOAD_GRACE_MB` (12 MiB by default). A single file larger than the hard cap is rejected (`413`). Otherwise the new file is stored; if usage is then over the hard cap, oldest files for that tenant are deleted until usage is at or below the cap. Going from under 10 MiB to 12 MiB is allowed (the overdraft). Files are not deleted just to stay under 10 MiB.

## POST /api/upload

**Authentication:** JWT (`Authorization: Bearer <token>`)

**Format:** `multipart/form-data`

**Required fields:**

- `handler`: Deployed function with `META_TYPE=upload-handler`
- `file`: File bytes
- `description`: Shown in the download list
- `short_name`: `[A-Za-z0-9_-]{1,64}` — used in the stored filename

The server persists first (name `{tenant}_{id}_{short_name}`), then passes the stored path as the handler’s first argument.

**Handler env (in addition to the usual `SRV_*` vars):**

- `SRV_FILE_ID`: Numeric id
- `SRV_FILE_NAME`: Stored basename
- `SRV_USER_ID`: Tenant id from the JWT

**Response:**

- Async (`META_RUN_METHOD=async`): `{"id":1,"filename":"...","status":"success"}`
- Sync: `{"id":1,"filename":"...","result": <handler JSON>}`

### Upload handler metadata

- **META_TYPE=upload-handler** (required)
- **META_RUN_METHOD=sync|async** (default sync)

### Server variables

Same as other functions (`SRV_JSON_OUT`, `SRV_INTERNAL_KEY`, `SRV_USER_ID`, `SRV_PROTOCOL`, `SRV_PORT`, `SRV_FILES_DIR`), plus `SRV_FILE_ID` and `SRV_FILE_NAME` on this path.

Function-to-function URLs use `localhost`: `${SRV_PROTOCOL}://localhost:${SRV_PORT}`

### Execution flow

- File is persisted under `SRV_FILES_DIR` (default `/files`) with a tenant-prefixed name
- Path is passed as the first command-line argument
- Sync: handler writes JSON to `SRV_JSON_OUT`; that JSON is returned in `result`
- Async: handler runs in the background; the HTTP response is id/filename/status

![Function Upload Handler Execution Flow](diagrams/function-upload-handler.svg)

## POST /api/files

Functions persist files here (no handler).

**Authentication:** `INTERNAL_KEY` header (or `Authorization: Bearer <internal-key>`), same as function-to-function calls. Value comes from `SRV_INTERNAL_KEY`.

**Format:** `multipart/form-data`

**Required fields:** `file`, `description`, `short_name`, `tenant_id`

Internal functions have no `SRV_USER_ID`; pass the tenant in `tenant_id`.

**Response:** `{"id":1,"filename":"..."}`

## GET /api/download/list

**Authentication:** JWT

```json
{
  "max_kb": 10240,
  "used_kb": 12,
  "files": [
    {"id":1,"created_at":"2026-09-19T12:00:00Z","description":"...","filename":"...","size_kb":12}
  ]
}
```

`max_kb` is `USER_UPLOAD_MB` in KiB (1024-byte units). `used_kb` is the sum of stored sizes and can sit above `max_kb` into the grace window. `size_kb` is each file’s size at persist time (floored to KiB). `filename` is the stored basename, not a server path. `created_at` is when the file was persisted (RFC3339).

## GET /api/download/{id}

**Authentication:** JWT

Serves the file if it belongs to the JWT tenant. Missing or other-tenant ids return `404`.
