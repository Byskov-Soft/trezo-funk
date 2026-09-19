# Deployment

**Deploy functions and processes** via `POST /api/deploy` with multipart form-data.

**Same endpoint** is used for both functions and processes.

**Authentication:** API key required in `Authorization: Bearer <api-key>` header

**Required fields:**

- `name`: Function name (1-255 chars)
- `file`: Deployable artifact (native binary or bundled JavaScript, depending on runtime mode)

**Optional fields:**

- `description`: Function description
- `env`: JSON object with environment variables

## Runtime Selection (`META_RUNTIME`)

Set runtime behavior with environment variable `META_RUNTIME`:

- `native` (default): executes artifact directly (`<artifact> <inputArg?>`)
- `node`: executes artifact with Node.js (`node <artifact> <inputArg?>`)

If `META_RUNTIME` is missing, trezo-funk defaults to `native` for backward compatibility with existing deployments.

**Example Request:**

```bash
curl -X POST http://localhost:8080/api/deploy \
  -H "Authorization: Bearer <api-key>" \
  -F "name=my-function" \
  -F "description=My awesome function" \
  -F "file=@./my-function-binary" \
  -F 'env={
    "META_TYPE": "default",
    "DB_HOST": "localhost",
    "DB_PORT": "5432",
    "DB_USER": "postgres",
    "DB_PASS": "secret",
    "DB_NAME": "data"
  }'
```

**Node runtime example (TypeScript bundle):**

```bash
curl -X POST http://localhost:8080/api/deploy \
  -H "Authorization: Bearer <api-key>" \
  -F "name=my-ts-function" \
  -F "file=@./dist/my-function.bundle.js" \
  -F 'env={
    "META_TYPE": "default",
    "META_RUNTIME": "node"
  }'
```

For `META_RUNTIME=node`, deploy a single-file JavaScript bundle generated from TypeScript (or JavaScript source). Runtime transpilation is intentionally out of scope for now.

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
- [Function :: Upload and Download](04-function-upload-download.md) - Upload, persist, list, and download
- [Process](06-process.md) - Process env vars

![Deployment Flow](diagrams/deployment.svg)

