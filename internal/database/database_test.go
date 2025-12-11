// Mocking strategy:
// - Database: Real (using actual PostgreSQL connection via test-integration.sh)

package database

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"trezo-funk/internal/config"
)

// GetTestConfig returns database configuration for integration tests
// Reads from environment variables set by test-integration.sh
func GetTestConfig(t *testing.T) config.DatabaseConfig {
	t.Helper()

	cfg := config.DatabaseConfig{
		Host:        getEnvOrDefault("FUNK_DB_HOST", "localhost"),
		Port:        getEnvAsIntOrDefault("FUNK_DB_PORT", 5555),
		User:        getEnvOrDefault("FUNK_DB_USER", "test_user"),
		Password:    getEnvOrDefault("FUNK_DB_PASSWORD", "test_password"),
		Database:    getEnvOrDefault("FUNK_DB_NAME", "test_db"),
		MaxConns:    10,
		MinConns:    2,
		MaxIdleTime: 10 * time.Minute,
	}

	if cfg.User == "" {
		t.Fatal("FUNK_DB_USER is required for integration tests")
	}
	if cfg.Password == "" {
		t.Fatal("FUNK_DB_PASSWORD is required for integration tests")
	}
	if cfg.Database == "" {
		t.Fatal("FUNK_DB_NAME is required for integration tests")
	}

	return cfg
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsIntOrDefault(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value := 0
	_, err := fmt.Sscanf(valueStr, "%d", &value)
	if err != nil {
		return defaultValue
	}
	return value
}

func TestIntNew_RealConnection(t *testing.T) {
	ctx := context.Background()
	cfg := GetTestConfig(t)

	db, err := New(ctx, cfg)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Verify connection is alive
	if err := db.Ping(ctx); err != nil {
		t.Errorf("Ping failed: %v", err)
	}
}

func TestIntConnectAndInitializeSchema_RealDatabase(t *testing.T) {
	ctx := context.Background()
	cfg := GetTestConfig(t)

	db, err := ConnectAndInitializeSchema(ctx, cfg)
	if err != nil {
		t.Fatalf("Failed to connect and initialize schema: %v", err)
	}
	defer db.Close()

	// Verify connection is alive
	if err := db.Ping(ctx); err != nil {
		t.Errorf("Ping failed: %v", err)
	}
}

func TestIntPing_RealDatabase(t *testing.T) {
	ctx := context.Background()
	cfg := GetTestConfig(t)

	db, err := New(ctx, cfg)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Test Ping multiple times to verify connection stability
	for i := 0; i < 3; i++ {
		if err := db.Ping(ctx); err != nil {
			t.Errorf("Ping attempt %d failed: %v", i+1, err)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func TestIntClose_RealDatabase(t *testing.T) {
	ctx := context.Background()
	cfg := GetTestConfig(t)

	db, err := New(ctx, cfg)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}

	// Verify connection works before close
	if err := db.Ping(ctx); err != nil {
		t.Errorf("Ping before close failed: %v", err)
	}

	// Close connection
	db.Close()

	// Verify connection is closed (Ping should fail)
	if err := db.Ping(ctx); err == nil {
		t.Error("Ping after close should fail, but it succeeded")
	}
}

// setupTestDB creates a database connection and initializes schema for testing
// This helper function is shared across all query test files
func setupTestDB(t *testing.T) *DB {
	t.Helper()
	ctx := context.Background()
	cfg := GetTestConfig(t)

	db, err := ConnectAndInitializeSchema(ctx, cfg)
	if err != nil {
		t.Fatalf("Failed to setup test database: %v", err)
	}
	return db
}

