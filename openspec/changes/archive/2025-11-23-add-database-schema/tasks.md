## 1. Schema Definition

- [x] 1.1 Create `internal/database/schema.go` file
- [x] 1.2 Define `function` table schema with columns: id (SERIAL PRIMARY KEY), created_at (TIMESTAMP), updated_at (TIMESTAMP), name (TEXT), description (TEXT), binary (BYTEA)
- [x] 1.3 Define `environment` table schema with columns: id (SERIAL PRIMARY KEY), function_id (INTEGER REFERENCES function(id)), key (TEXT), value (TEXT)
- [x] 1.4 Add appropriate constraints (NOT NULL where required, unique constraints if needed)
- [x] 1.5 Add indexes for foreign key relationships and common query patterns
- [x] 1.6 Use `CREATE TABLE IF NOT EXISTS` statements to make schema creation idempotent

## 2. Schema Initialization

- [x] 2.1 Create `InitializeSchema(ctx context.Context, db *DB) error` function in schema.go
- [x] 2.2 Function executes CREATE TABLE IF NOT EXISTS statements for both tables
- [x] 2.3 Function handles errors appropriately and returns descriptive error messages
- [x] 2.4 Add GoDoc comment documenting the initialization function

## 3. Integration with Database Connection

- [x] 3.1 Update `database.New()` function to call `InitializeSchema()` after successful connection
- [x] 3.2 Pass context and database instance to initialization function
- [x] 3.3 Handle initialization errors (log and return error to prevent startup with invalid schema)
- [x] 3.4 Add log message when schema is successfully initialized

## 4. Schema Documentation

- [x] 4.1 Add GoDoc comments describing each table and its purpose
- [x] 4.2 Document column types and constraints
- [x] 4.3 Document the relationship between function and environment tables
- [x] 4.4 Document automatic initialization behavior

## 5. Validation

- [x] 5.1 Verify schema.go follows Go formatting standards (gofmt)
- [x] 5.2 Verify SQL DDL syntax is valid PostgreSQL
- [x] 5.3 Verify foreign key relationship is properly defined
- [x] 5.4 Verify all required columns are included (created_at, updated_at, name, description, binary for function; function_id, key, value for environment)
- [x] 5.5 Test schema initialization on fresh database (tables are created)
- [x] 5.6 Test schema initialization on existing database (no errors, tables remain unchanged)
- [x] 5.7 Verify application starts successfully with schema initialization
