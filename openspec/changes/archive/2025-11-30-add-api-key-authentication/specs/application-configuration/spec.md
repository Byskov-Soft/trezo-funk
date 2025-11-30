## ADDED Requirements

### Requirement: API Key Configuration

The application SHALL support API key authentication through environment variables.

#### Scenario: API key loading

- **WHEN** application starts
- **THEN** `API_KEY` environment variable is read
- **AND** API key is stored in configuration
- **AND** API key is available to authentication middleware

#### Scenario: API key validation requirement

- **WHEN** `DISABLE_AUTH` is not set or is set to any value other than `"true"`
- **THEN** `API_KEY` environment variable is required
- **AND** configuration validation fails if `API_KEY` is empty
- **AND** configuration validation fails if `API_KEY` is shorter than 32 characters

#### Scenario: API key not required when auth disabled

- **WHEN** `DISABLE_AUTH` environment variable is set to `"true"`
- **THEN** `API_KEY` is not required
- **AND** configuration validation succeeds even if `API_KEY` is empty
- **AND** application starts successfully

#### Scenario: API key security

- **WHEN** API key is loaded from configuration
- **THEN** API key value is never logged
- **AND** API key is only used for authentication comparison
- **AND** API key is stored in memory only (not written to disk)

### Requirement: Authentication Disable Flag

The application SHALL support disabling authentication for testing purposes.

#### Scenario: Authentication enabled by default

- **WHEN** `DISABLE_AUTH` environment variable is not set
- **THEN** authentication is enabled
- **AND** API key validation is required on protected endpoints

#### Scenario: Explicit authentication disable

- **WHEN** `DISABLE_AUTH` environment variable is set to `"true"` (exact string, case-sensitive)
- **THEN** authentication is disabled
- **AND** all requests to protected endpoints are allowed without `Authorization` header
- **AND** API key validation is skipped

#### Scenario: Invalid disable values

- **WHEN** `DISABLE_AUTH` environment variable is set to any value other than `"true"` (e.g., `"True"`, `"1"`, `"yes"`)
- **THEN** authentication is enabled (not disabled)
- **AND** API key validation is required

#### Scenario: Warning on authentication disabled

- **WHEN** application starts with `DISABLE_AUTH=true`
- **THEN** warning message is logged indicating authentication is disabled
- **AND** warning states this should only be used for testing
- **AND** application continues startup normally

### Requirement: CORS Configuration

The application SHALL support CORS configuration for frontend integration.

#### Scenario: Default CORS configuration

- **WHEN** `CORS_ALLOWED_ORIGINS` environment variable is not set
- **THEN** CORS allows all origins (`*`)
- **AND** CORS allows methods: GET, POST, DELETE, OPTIONS
- **AND** CORS allows headers: Authorization, Content-Type
- **AND** CORS max age is set to 300 seconds

#### Scenario: Explicit CORS origins

- **WHEN** `CORS_ALLOWED_ORIGINS` environment variable is set (e.g., `"https://frontend.example.com"`)
- **THEN** CORS allows only specified origin
- **AND** CORS allows methods: GET, POST, DELETE, OPTIONS
- **AND** CORS allows headers: Authorization, Content-Type

#### Scenario: Multiple CORS origins

- **WHEN** `CORS_ALLOWED_ORIGINS` environment variable contains comma-separated origins (e.g., `"http://localhost:3000,https://frontend.example.com"`)
- **THEN** CORS allows all specified origins
- **AND** each origin is trimmed of whitespace
- **AND** CORS configuration is applied correctly

