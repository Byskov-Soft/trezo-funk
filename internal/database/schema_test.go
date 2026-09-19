// Mocking strategy:
// - Database: Real (using actual PostgreSQL connection via test-integration.sh)

package database

import (
	"context"
	"testing"
)

func TestIntInitializeSchema_CreatesTablesInRealDatabase(t *testing.T) {
	ctx := context.Background()
	cfg := GetTestConfig(t)

	// Create connection
	db, err := New(ctx, cfg)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize schema
	if err := InitializeSchema(ctx, db); err != nil {
		t.Fatalf("Failed to initialize schema: %v", err)
	}

	// Verify function table exists
	var functionTableExists bool
	err = db.Pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT FROM information_schema.tables 
			WHERE table_schema = 'public' 
			AND table_name = 'function'
		)
	`).Scan(&functionTableExists)
	if err != nil {
		t.Fatalf("Failed to check function table existence: %v", err)
	}
	if !functionTableExists {
		t.Error("Function table was not created")
	}

	// Verify environment table exists
	var environmentTableExists bool
	err = db.Pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT FROM information_schema.tables 
			WHERE table_schema = 'public' 
			AND table_name = 'environment'
		)
	`).Scan(&environmentTableExists)
	if err != nil {
		t.Fatalf("Failed to check environment table existence: %v", err)
	}
	if !environmentTableExists {
		t.Error("Environment table was not created")
	}

	var userFileTableExists bool
	err = db.Pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT FROM information_schema.tables
			WHERE table_schema = 'public'
			AND table_name = 'user_file'
		)
	`).Scan(&userFileTableExists)
	if err != nil {
		t.Fatalf("Failed to check user_file table existence: %v", err)
	}
	if !userFileTableExists {
		t.Error("user_file table was not created")
	}

	var createdAtExists bool
	err = db.Pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT FROM information_schema.columns
			WHERE table_schema = 'public'
			AND table_name = 'user_file'
			AND column_name = 'created_at'
		)
	`).Scan(&createdAtExists)
	if err != nil {
		t.Fatalf("Failed to check user_file.created_at: %v", err)
	}
	if !createdAtExists {
		t.Error("user_file.created_at column was not created")
	}

	var sizeBytesExists bool
	err = db.Pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT FROM information_schema.columns
			WHERE table_schema = 'public'
			AND table_name = 'user_file'
			AND column_name = 'size_bytes'
		)
	`).Scan(&sizeBytesExists)
	if err != nil {
		t.Fatalf("Failed to check user_file.size_bytes: %v", err)
	}
	if !sizeBytesExists {
		t.Error("user_file.size_bytes column was not created")
	}
}

func TestIntInitializeSchema_IsIdempotent_RealDatabase(t *testing.T) {
	ctx := context.Background()
	cfg := GetTestConfig(t)

	// Create connection
	db, err := New(ctx, cfg)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize schema first time
	if err := InitializeSchema(ctx, db); err != nil {
		t.Fatalf("Failed to initialize schema (first time): %v", err)
	}

	// Initialize schema second time (should not error)
	if err := InitializeSchema(ctx, db); err != nil {
		t.Fatalf("Failed to initialize schema (second time): %v", err)
	}

	// Verify tables still exist
	var functionTableExists bool
	err = db.Pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT FROM information_schema.tables 
			WHERE table_schema = 'public' 
			AND table_name = 'function'
		)
	`).Scan(&functionTableExists)
	if err != nil {
		t.Fatalf("Failed to check function table existence: %v", err)
	}
	if !functionTableExists {
		t.Error("Function table should still exist after second initialization")
	}
}

func TestIntInitializeSchema_CreatesCorrectTableStructure(t *testing.T) {
	ctx := context.Background()
	cfg := GetTestConfig(t)

	// Create connection and initialize schema
	db, err := ConnectAndInitializeSchema(ctx, cfg)
	if err != nil {
		t.Fatalf("Failed to connect and initialize schema: %v", err)
	}
	defer db.Close()

	// Verify function table structure
	var columnCount int
	err = db.Pool.QueryRow(ctx, `
		SELECT COUNT(*) 
		FROM information_schema.columns 
		WHERE table_schema = 'public' 
		AND table_name = 'function'
	`).Scan(&columnCount)
	if err != nil {
		t.Fatalf("Failed to check function table columns: %v", err)
	}
	// Expected columns: id, created_at, updated_at, name, description, binary
	if columnCount < 6 {
		t.Errorf("Function table should have at least 6 columns, got %d", columnCount)
	}

	// Verify environment table structure
	err = db.Pool.QueryRow(ctx, `
		SELECT COUNT(*) 
		FROM information_schema.columns 
		WHERE table_schema = 'public' 
		AND table_name = 'environment'
	`).Scan(&columnCount)
	if err != nil {
		t.Fatalf("Failed to check environment table columns: %v", err)
	}
	// Expected columns: id, function_id, key, value
	if columnCount < 4 {
		t.Errorf("Environment table should have at least 4 columns, got %d", columnCount)
	}
}

func TestIntInitializeSchema_CreatesIndexes(t *testing.T) {
	ctx := context.Background()
	cfg := GetTestConfig(t)

	// Create connection and initialize schema
	db, err := ConnectAndInitializeSchema(ctx, cfg)
	if err != nil {
		t.Fatalf("Failed to connect and initialize schema: %v", err)
	}
	defer db.Close()

	// Verify indexes exist
	var indexCount int
	err = db.Pool.QueryRow(ctx, `
		SELECT COUNT(*) 
		FROM pg_indexes 
		WHERE schemaname = 'public' 
		AND (
			indexname LIKE 'idx_environment%' 
			OR indexname LIKE 'idx_function%'
		)
	`).Scan(&indexCount)
	if err != nil {
		t.Fatalf("Failed to check indexes: %v", err)
	}
	// Expected indexes: idx_environment_function_id, idx_environment_key,
	// idx_environment_function_key, idx_function_name
	if indexCount < 4 {
		t.Errorf("Expected at least 4 indexes, got %d", indexCount)
	}
}
