// Mocking strategy:
// - Database: Real (using actual PostgreSQL connection via test-integration.sh)

package database

import (
	"context"
	"testing"
)

// TestGetFunctionEnvVars_WithMultipleVariables_Integration tests retrieving multiple environment variables
func TestIntGetFunctionEnvVars_WithMultipleVariables_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	name := "test-function-env-vars"
	defer func() {
		cleanupTx, err := db.Pool.Begin(ctx)
		if err != nil {
			t.Logf("Failed to begin cleanup transaction: %v", err)
			return
		}
		if _, err := cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", name); err != nil {
			t.Logf("Failed to delete function during cleanup: %v", err)
		}
		if err := cleanupTx.Commit(ctx); err != nil {
			t.Logf("Failed to commit cleanup transaction: %v", err)
		}
	}()

	// Insert a function with multiple environment variables
	description := "Test function"
	binary := []byte("test binary")
	expectedEnvVars := map[string]string{
		"KEY1": "value1",
		"KEY2": "value2",
		"KEY3": "value3",
		"KEY4": "value4",
	}

	insertResult, err := db.UpsertFunction(ctx, name, description, binary, expectedEnvVars)
	if err != nil {
		t.Fatalf("Failed to insert function: %v", err)
	}

	// Retrieve environment variables
	envVars, err := db.GetFunctionEnvVars(ctx, insertResult.ID)
	if err != nil {
		t.Fatalf("GetFunctionEnvVars failed: %v", err)
	}

	// Verify environment variables
	if len(envVars) != len(expectedEnvVars) {
		t.Errorf("Expected %d environment variables, got %d", len(expectedEnvVars), len(envVars))
	}
	for key, expectedValue := range expectedEnvVars {
		if actualValue, ok := envVars[key]; !ok {
			t.Errorf("Expected environment variable %s not found", key)
		} else if actualValue != expectedValue {
			t.Errorf("Expected %s=%s, got %s=%s", key, expectedValue, key, actualValue)
		}
	}
}

// TestGetFunctionEnvVars_EmptyResult_Integration tests returning empty map when no env vars exist
func TestIntGetFunctionEnvVars_EmptyResult_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	name := "test-function-no-env"
	defer func() {
		cleanupTx, err := db.Pool.Begin(ctx)
		if err != nil {
			t.Logf("Failed to begin cleanup transaction: %v", err)
			return
		}
		if _, err := cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", name); err != nil {
			t.Logf("Failed to delete function during cleanup: %v", err)
		}
		if err := cleanupTx.Commit(ctx); err != nil {
			t.Logf("Failed to commit cleanup transaction: %v", err)
		}
	}()

	// Insert a function with no environment variables
	description := "Test function"
	binary := []byte("test binary")
	envVars := map[string]string{}

	insertResult, err := db.UpsertFunction(ctx, name, description, binary, envVars)
	if err != nil {
		t.Fatalf("Failed to insert function: %v", err)
	}

	// Retrieve environment variables
	envVarsResult, err := db.GetFunctionEnvVars(ctx, insertResult.ID)
	if err != nil {
		t.Fatalf("GetFunctionEnvVars failed: %v", err)
	}

	// Verify empty result
	if envVarsResult == nil {
		t.Error("Expected empty map, got nil")
	}
	if len(envVarsResult) != 0 {
		t.Errorf("Expected empty map, got %d variables", len(envVarsResult))
	}
}

