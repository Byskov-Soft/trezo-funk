# Deployment

**Deploy functions and processes** via `POST /api/deploy` with multipart form-data.

**Same endpoint** is used for both functions and processes.

**Authentication:** API key required in `Authorization: Bearer <api-key>` header

**Required fields:**

- `name`: Function name (1-255 chars)
- `file`: Compiled binary

**Optional fields:**

- `description`: Function description
- `env`: JSON object with environment variables

**Deploying same name** updates existing function (replaces binary and env vars).

**Response (201 Created / 200 OK):**

```json
{
  "id": 1,
  "name": "my-function",
  "description": "Function description",
  "created_at": "2025-01-15T10:30:00Z",
  "updated_at": "2025-01-15T10:30:00Z",
  "is_update": false
}
```

The `is_update` field indicates whether the deployment created a new function (`false`) or updated an existing one (`true`).

## Environment Variables

Environment variables are configured per function type. See specific pages for details:

- [Function :: Default](02-function-default.md) - Default function env vars
- [Function :: Internal](03-function-internal.md) - Internal function env vars
- [Function :: Upload Handler](04-function-upload-handler.md) - Upload handler env vars
- [Process](06-process.md) - Process env vars

![Deployment Flow](diagrams/deployment.svg)

