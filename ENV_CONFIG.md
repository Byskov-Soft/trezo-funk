# Environment Configuration

This project uses environment variables for configuration, particularly for PostgreSQL database connection settings.

## Setup

1. Copy the example environment file:
   ```bash
   cp .env-example .env
   ```

2. Review and modify the values in `.env` as needed for your local development environment.

## Environment Variables

### Database Configuration

- `DB_HOST` - PostgreSQL server hostname (default: localhost)
- `DB_PORT` - PostgreSQL server port (default: 5432)
- `DB_USER` - PostgreSQL username (default: postgres)
- `DB_PASSWORD` - PostgreSQL password (default: postgres)
- `DB_NAME` - PostgreSQL database name (default: trezo_funk)

## Usage

The `.env` file is automatically loaded by applications that support environment variable loading. Make sure to:

- Never commit the `.env` file to version control (it's already in `.gitignore`)
- Use `.env-example` as a template for new environment setups
- Update values according to your local PostgreSQL configuration

## Docker Compose Integration

When using Docker Compose for local development, these environment variables should match the PostgreSQL container configuration defined in `docker-compose.yml`.