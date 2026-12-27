# Server Configuration

The server is configured via environment variables. This document highlights key server-side configurations.
## Core Configuration

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `SERVER_HOST` | Binding address | `0.0.0.0` | No |
| `SERVER_PORT` | Listening port | `8080` | No |
| `FILES_DIR` | Shared directory for uploads and generated downloads | `/files` | No |
| `USER_UPLOAD_MB` | Per-tenant stored file keep-limit (MiB) | `10` | No |
| `UPLOAD_GRACE_MB` | Extra quota before oldest files are evicted (MiB) | `2` | No |
| `GO_ENV` | Environment (development, production) | `development` | No |

## Database Connection

| Variable | Description | Default |
|----------|-------------|---------|
| `FUNK_DB_HOST` | PostgreSQL hostname | `localhost` |
| `FUNK_DB_PORT` | PostgreSQL port | `5432` |
| `FUNK_DB_USER` | PostgreSQL username | - |
| `FUNK_DB_PASSWORD` | PostgreSQL password | - |
| `FUNK_DB_NAME` | Database name | `trezo_funk` |

**Production Tip**: Tune connection pooling based on traffic.
- `FUNK_DB_MAX_CONNS`: Max connections (default: 10)
- `FUNK_DB_MIN_CONNS`: Min connections (default: 2)

## Authentication & Security

| Variable | Description | Required |
|----------|-------------|----------|
| `API_KEY` | Key for management endpoints | Yes (unless `DISABLE_AUTH=true`) |
| `JWT_SECRET` | Secret for signing JWT tokens | Yes (for function auth) |
| `JWT_EXPIRATION` | Token expiration | No (default: `24h`) |
| `CORS_ALLOWED_ORIGINS` | Allowed CORS origins | No (default: `*`) |

**Security Note**:
- `API_KEY` protects deployment and management endpoints.

- `JWT_SECRET` is used for `POST /api/funk/{name}` execution endpoints and for download/list/upload user endpoints.

Stored files (quota, list, download by id) are documented in [Upload and Download](../function-development/04-function-upload-download.md). Unregistered files in `FILES_DIR` are still deleted after 5 minutes.

- **Obtaining JWTs**: To generate tokens, you must deploy functions named `auth-login` and `auth-sign-up`. These are exposed at `/api/auth/login` and `/api/auth/sign-up`. See [User Authentication](../function-development/05-function-user-auth.md).

- Never use `DISABLE_AUTH=true` in production.

## Timeouts

Configure timeouts to match your workload and client expectations.

| Variable | Description | Default |
|----------|-------------|---------|
| `SERVER_READ_TIMEOUT` | Request read timeout | `15s` |
| `SERVER_WRITE_TIMEOUT` | Response write timeout | `15s` |
| `FUNCTION_EXECUTION_TIMEOUT` | Max execution time for functions | `30s` |

**Important**: `FUNCTION_EXECUTION_TIMEOUT` limits how long a synchronous function call can run. Ensure your HTTP clients have a slightly longer timeout.
