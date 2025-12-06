## ADDED Requirements

### Requirement: JWT Configuration

The application SHALL support JWT authentication configuration via environment variables.

#### Scenario: JWT_SECRET environment variable

- **WHEN** application starts
- **AND** JWT features are desired
- **THEN** `JWT_SECRET` environment variable must be set
- **AND** `JWT_SECRET` must be at least 32 characters long
- **AND** `JWT_SECRET` is used for signing and verifying JWT tokens

#### Scenario: JWT_SECRET validation

- **WHEN** `JWT_SECRET` environment variable is set
- **AND** value is shorter than 32 characters
- **THEN** application logs warning about insecure JWT secret
- **AND** application continues to start (JWT features will work but are insecure)

#### Scenario: JWT_SECRET not configured

- **WHEN** `JWT_SECRET` environment variable is not set or is empty
- **THEN** JWT features are disabled
- **AND** `/api/auth/login` endpoint returns 503 Service Unavailable
- **AND** application starts successfully (JWT is optional)

#### Scenario: JWT_SECRET security

- **WHEN** JWT_SECRET is loaded from configuration
- **THEN** JWT_SECRET value is never logged
- **AND** JWT_SECRET is only used for token signing and verification
- **AND** JWT_SECRET is stored in memory only (not written to disk)

#### Scenario: JWT_EXPIRATION environment variable

- **WHEN** application starts
- **AND** `JWT_EXPIRATION` environment variable is set
- **THEN** value is parsed as Go duration (e.g., `1h`, `24h`, `7d`)
- **AND** parsed duration is used for token expiration

#### Scenario: JWT_EXPIRATION default value

- **WHEN** `JWT_EXPIRATION` environment variable is not set
- **THEN** default value of `24h` is used for token expiration

#### Scenario: JWT_EXPIRATION validation

- **WHEN** `JWT_EXPIRATION` environment variable is set
- **AND** value is not a valid Go duration
- **THEN** default value of `24h` is used
- **AND** warning is logged about invalid expiration value

