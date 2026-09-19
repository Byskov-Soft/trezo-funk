package database

import (
	"context"
	"fmt"
	"log"
)

// InitializeSchema creates the database tables if they don't exist
// This function should be called after establishing a database connection
func InitializeSchema(ctx context.Context, db *DB) error {
	// Create function table
	functionTableSQL := `
	CREATE TABLE IF NOT EXISTS function (
		id SERIAL PRIMARY KEY,
		created_at TIMESTAMP NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
		name TEXT NOT NULL,
		description TEXT,
		"binary" BYTEA,
		pid INTEGER,
		restart_count INTEGER DEFAULT 0,
		enabled BOOLEAN
	);`

	// Create environment table
	environmentTableSQL := `
	CREATE TABLE IF NOT EXISTS environment (
		id SERIAL PRIMARY KEY,
		function_id INTEGER NOT NULL REFERENCES function(id) ON DELETE CASCADE,
		key TEXT NOT NULL,
		value TEXT NOT NULL
	);`

	userFileTableSQL := `
	CREATE TABLE IF NOT EXISTS user_file (
		id SERIAL PRIMARY KEY,
		created_at TIMESTAMP NOT NULL DEFAULT NOW(),
		tenant_id TEXT NOT NULL,
		description TEXT NOT NULL,
		file_path TEXT NOT NULL,
		size_bytes BIGINT NOT NULL DEFAULT 0
	);`

	userFileCreatedAtSQL := `ALTER TABLE user_file ADD COLUMN IF NOT EXISTS created_at TIMESTAMP NOT NULL DEFAULT NOW();`
	userFileSizeBytesSQL := `ALTER TABLE user_file ADD COLUMN IF NOT EXISTS size_bytes BIGINT NOT NULL DEFAULT 0;`

	// Create indexes for better query performance
	indexes := []string{
		"CREATE INDEX IF NOT EXISTS idx_environment_function_id ON environment(function_id);",
		"CREATE INDEX IF NOT EXISTS idx_environment_key ON environment(key);",
		"CREATE UNIQUE INDEX IF NOT EXISTS idx_environment_function_key ON environment(function_id, key);",
		"CREATE INDEX IF NOT EXISTS idx_function_name ON function(name);",
		"CREATE INDEX IF NOT EXISTS idx_function_pid ON function(pid) WHERE pid IS NOT NULL;",
		"CREATE INDEX IF NOT EXISTS idx_user_file_tenant_id ON user_file(tenant_id);",
	}

	// Execute function table creation
	if _, err := db.Pool.Exec(ctx, functionTableSQL); err != nil {
		return fmt.Errorf("failed to create function table: %w", err)
	}

	// Execute environment table creation
	if _, err := db.Pool.Exec(ctx, environmentTableSQL); err != nil {
		return fmt.Errorf("failed to create environment table: %w", err)
	}

	if _, err := db.Pool.Exec(ctx, userFileTableSQL); err != nil {
		return fmt.Errorf("failed to create user_file table: %w", err)
	}

	if _, err := db.Pool.Exec(ctx, userFileCreatedAtSQL); err != nil {
		return fmt.Errorf("failed to add user_file.created_at: %w", err)
	}

	if _, err := db.Pool.Exec(ctx, userFileSizeBytesSQL); err != nil {
		return fmt.Errorf("failed to add user_file.size_bytes: %w", err)
	}

	// Create indexes
	for _, indexSQL := range indexes {
		if _, err := db.Pool.Exec(ctx, indexSQL); err != nil {
			return fmt.Errorf("failed to create index: %w", err)
		}
	}

	log.Println("Database schema initialized successfully")
	return nil
}
