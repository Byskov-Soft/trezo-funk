# database-schema Specification

## Purpose
TBD - created by archiving change add-database-schema. Update Purpose after archive.
## Requirements
### Requirement: Database Schema Definition

The application SHALL define a database schema for storing function executables and environment variables in a `schema.go` file.

#### Scenario: Schema file location

- **WHEN** database package is examined
- **THEN** `internal/database/schema.go` file exists
- **AND** schema.go contains SQL DDL statements for table creation

#### Scenario: Function table definition

- **WHEN** schema.go is examined
- **THEN** `function` table is defined with the following columns:
- **AND** `id` column exists as SERIAL PRIMARY KEY
- **AND** `created_at` column exists as TIMESTAMP with NOT NULL constraint
- **AND** `updated_at` column exists as TIMESTAMP with NOT NULL constraint
- **AND** `name` column exists as TEXT with NOT NULL constraint
- **AND** `description` column exists as TEXT (nullable)
- **AND** `binary` column exists as BYTEA for storing executable binary data

#### Scenario: Environment table definition

- **WHEN** schema.go is examined
- **THEN** `environment` table is defined with the following columns:
- **AND** `id` column exists as SERIAL PRIMARY KEY
- **AND** `function_id` column exists as INTEGER with NOT NULL constraint
- **AND** `function_id` column has a FOREIGN KEY constraint referencing `function(id)`
- **AND** `key` column exists as TEXT with NOT NULL constraint
- **AND** `value` column exists as TEXT (nullable)

#### Scenario: Table relationship

- **WHEN** schema.go is examined
- **THEN** `environment` table has a foreign key relationship to `function` table
- **AND** foreign key constraint ensures referential integrity between environment and function tables
- **AND** multiple environment records can reference the same function (one-to-many relationship)

#### Scenario: Schema documentation

- **WHEN** schema.go is examined
- **THEN** each table definition includes GoDoc comments describing its purpose
- **AND** column definitions include comments where necessary for clarity

### Requirement: Schema Initialization

The application SHALL automatically initialize the database schema on startup, creating tables if they do not exist.

#### Scenario: Schema initialization function

- **WHEN** schema.go is examined
- **THEN** `InitializeSchema(ctx context.Context, db *DB) error` function exists
- **AND** function executes CREATE TABLE IF NOT EXISTS statements for function and environment tables
- **AND** function returns error if schema creation fails

#### Scenario: Automatic initialization on startup

- **WHEN** application starts and database connection is established
- **THEN** schema initialization function is called automatically
- **AND** tables are created if they do not exist
- **AND** application continues startup if tables already exist (no error)
- **AND** application fails to start if schema initialization fails

#### Scenario: Idempotent schema creation

- **WHEN** schema initialization is called multiple times
- **THEN** no errors occur if tables already exist
- **AND** existing tables and data remain unchanged
- **AND** schema initialization completes successfully

