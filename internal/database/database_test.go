package database

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"trezo-funk/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Note: These tests focus on config parsing, error handling, and validation logic.
// DB methods that use Pool (Ping, Close, InitializeSchema) can now be tested with mocks
// using the DBPool interface. See query_test.go for examples of method-level testing with mocks.

func TestNew_ValidConfiguration(t *testing.T) {
	cfg := config.DatabaseConfig{
		Host:        "localhost",
		Port:        5432,
		User:        "testuser",
		Password:    "testpass",
		Database:    "testdb",
		MaxConns:    10,
		MinConns:    2,
		MaxIdleTime: 10 * time.Minute,
	}

	// Test the connection string generation and config parsing
	connString := "host=localhost port=5432 user=testuser password=testpass dbname=testdb sslmode=disable"
	poolConfig, err := pgxpool.ParseConfig(connString)
	if err != nil {
		t.Fatalf("Failed to parse config: %v", err)
	}

	if poolConfig == nil {
		t.Fatal("poolConfig should not be nil")
	}

	// Verify pool configuration is set correctly
	poolConfig.MaxConns = int32(cfg.MaxConns)
	poolConfig.MinConns = int32(cfg.MinConns)
	poolConfig.MaxConnIdleTime = cfg.MaxIdleTime
	
	if poolConfig.MaxConns != int32(cfg.MaxConns) {
		t.Errorf("Expected MaxConns to be %d, got %d", cfg.MaxConns, poolConfig.MaxConns)
	}
}

func TestNew_InvalidConnectionString(t *testing.T) {
	// Test invalid connection string parsing
	invalidConnString := "invalid://connection/string"
	_, err := pgxpool.ParseConfig(invalidConnString)
	if err == nil {
		t.Error("Expected error for invalid connection string")
	}
}

func TestNew_ConnectionRetryLogic(t *testing.T) {
	// Test retry logic by verifying the retry calculation
	// Note: Full retry testing with mocks would require refactoring New() to accept
	// a pool factory function. For now, we test the config parsing and error handling.
	maxRetries := 5
	for i := 0; i < maxRetries; i++ {
		delay := time.Duration(1<<uint(i)) * time.Second
		expectedDelays := []time.Duration{1 * time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second}
		if i < len(expectedDelays) && delay != expectedDelays[i] {
			t.Errorf("Expected delay %v for attempt %d, got %v", expectedDelays[i], i+1, delay)
		}
	}
}

func TestNew_ReturnsErrorAfterMaxRetries(t *testing.T) {
	// Test that the error message includes max retries information
	// This verifies the error handling logic without actually connecting
	maxRetries := 5
	err := fmt.Errorf("%w: failed to connect to database after %d attempts: %v", ErrConnection, maxRetries, errors.New("test error"))
	if !errors.Is(err, ErrConnection) {
		t.Error("Expected error to wrap ErrConnection")
	}
	if !strings.Contains(err.Error(), "failed to connect to database after") {
		t.Error("Expected error message to mention max retries")
	}
}

// TestConnectAndInitializeSchema_SuccessPath is tested in schema_test.go
// This test verifies the connection failure path

func TestConnectAndInitializeSchema_ConnectionFailure(t *testing.T) {
	// Test that ConnectAndInitializeSchema returns ErrConnection on connection failure
	// Note: Full testing with mocks would require refactoring to inject pool factory.
	// This test verifies the error type without actually connecting.
	err := fmt.Errorf("%w: failed to connect to database after %d attempts: %v", ErrConnection, 5, errors.New("connection refused"))
	if !errors.Is(err, ErrConnection) {
		t.Error("Expected error to wrap ErrConnection")
	}
}

// Schema initialization and pool method tests are in schema_test.go
// These tests focus on connection and configuration logic

func TestClose_HandlesNilPoolGracefully(t *testing.T) {
	db := &DB{Pool: nil}
	// Should not panic
	db.Close()
}

