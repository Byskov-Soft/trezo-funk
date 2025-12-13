## MODIFIED Requirements

### Requirement: Funk Execution Endpoint

The application SHALL provide a POST endpoint at `/api/funk/<function-name>` for executing deployed functions by name.

#### Scenario: Environment variable injection

- **WHEN** POST request is made to `/api/funk/<function-name>`
- **THEN** all environment variables associated with the function are retrieved from database
- **AND** all metadata variables (`META_*` prefixed) are included in environment variables
- **AND** environment variables are set in the execution environment before running the binary
- **AND** `SRV_JSON_OUT` environment variable is automatically injected with the path where the function must write its JSON output
- **AND** `SRV_INTERNAL_KEY` environment variable is automatically injected with the internal key for function-to-function calls
- **AND** `SRV_PROTOCOL` environment variable is automatically injected with the protocol value (currently "http")
- **AND** `SRV_PORT` environment variable is automatically injected with the server's listening port
- **AND** binary is executed with environment variables available and JSON file path as argument (e.g., `VAR1=VALUE1 META_TYPE=default META_LOG_LEVEL=info SRV_JSON_OUT=/tmp/output.json SRV_INTERNAL_KEY=<key> SRV_PROTOCOL=http SRV_PORT=8080 <binary> /tmp/trezo-funk/<id>-<update-time>.json`)

## MODIFIED Requirements

### Requirement: PROTOCOL Environment Variable Injection

The application SHALL automatically inject server-related environment variables with `SRV_` prefix into all function executions to enable proper URL construction for function-to-function calls.

#### Scenario: SRV_ variables automatic injection for all functions

- **WHEN** POST request is made to `/api/funk/<function-name>` for any function
- **THEN** `SRV_JSON_OUT` environment variable is automatically injected with the output file path
- **AND** `SRV_INTERNAL_KEY` environment variable is automatically injected with the internal key for function-to-function calls
- **AND** `SRV_PROTOCOL` environment variable is automatically injected (currently "http", will be "https" when SSL support is added)
- **AND** `SRV_PORT` environment variable is automatically injected with the server's listening port (from `SERVER_PORT` config, default 8080)
- **AND** all `SRV_*` variables are available to the function during execution
- **AND** functions can construct server URLs using `SRV_PROTOCOL` and `SRV_PORT` (host is always "localhost" for function-to-function calls)
- **AND** when functions forward the internal key in HTTP headers, they must use the `INTERNAL_KEY` header name (not `SRV_INTERNAL_KEY`)

#### Scenario: SRV_ variables for long-running processes

- **WHEN** long-running process is started (via deployment with `META_TYPE=process` or via `/api/process/{function-name}/start`)
- **THEN** `SRV_INTERNAL_KEY` environment variable is automatically injected into the process environment
- **AND** `SRV_PROTOCOL` environment variable is automatically injected into the process environment (currently "http")
- **AND** `SRV_PORT` environment variable is automatically injected with the server's listening port
- **AND** internal key, protocol and port values are obtained from server configuration
- **AND** `SRV_INTERNAL_KEY`, `SRV_PROTOCOL` and `SRV_PORT` values remain available for the lifetime of the process
- **AND** processes can construct server URLs using these variables for function-to-function calls
- **AND** when processes forward the internal key in HTTP headers, they must use the `INTERNAL_KEY` header name (not `SRV_INTERNAL_KEY`)

#### Scenario: Server variable prefix convention

- **WHEN** any function or process is executed
- **THEN** all server-created environment variables use the `SRV_` prefix
- **AND** `SRV_` prefixed variables are distinct from user-defined variables and metadata variables (`META_*`)
- **AND** functions can reliably identify which variables are provided by the server infrastructure

