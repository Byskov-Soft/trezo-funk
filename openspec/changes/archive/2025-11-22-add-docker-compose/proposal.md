# Change: Add Docker Compose Configuration

## Why
We need a docker-compose file to easily run PostgreSQL 18 for local development and testing. This will provide a consistent database environment across different machines and simplify the setup process for developers.

## What Changes
- Add docker-compose.yml file with PostgreSQL 18 service
- Container names prefixed with "trezo-funk-" as requested
- Configure appropriate PostgreSQL settings for development
- Add volume for data persistence
- Set environment variables for database configuration

## Impact
- Affected specs: development-environment
- Affected code: project root (docker-compose.yml)
- No breaking changes to existing functionality