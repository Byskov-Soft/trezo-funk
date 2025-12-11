// Mocking strategy:
// - Database: Real (using actual PostgreSQL connection via test-integration.sh)

package database

import (
	"context"
	"testing"
)

// TestUpdateProcessPID_ExistingFunction_Integration tests updating PID for an existing function
func TestIntUpdateProcessPID_ExistingFunction_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	// Insert a function first
	name := "test-process-pid"
	defer func() {
		cleanupTx, _ := db.Pool.Begin(ctx)
		_, _ = cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
		_ = cleanupTx.Commit(ctx)
	}()

	result, err := db.UpsertFunction(ctx, name, "Test function", []byte("binary"), map[string]string{})
	if err != nil {
		t.Fatalf("Failed to insert function: %v", err)
	}

	// Update PID
	pid := 12345
	err = db.UpdateProcessPID(ctx, result.ID, &pid)
	if err != nil {
		t.Fatalf("UpdateProcessPID failed: %v", err)
	}

	// Verify PID was updated
	retrievedPID, err := db.GetProcessPID(ctx, result.ID)
	if err != nil {
		t.Fatalf("GetProcessPID failed: %v", err)
	}
	if retrievedPID == nil {
		t.Fatal("Expected PID to be set, got nil")
	}
	if *retrievedPID != pid {
		t.Errorf("Expected PID %d, got %d", pid, *retrievedPID)
	}
}

// TestUpdateProcessPID_NonExistentFunction_Integration tests updating PID for non-existent function
func TestIntUpdateProcessPID_NonExistentFunction_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	pid := 12345
	err := db.UpdateProcessPID(ctx, 99999, &pid)
	if err == nil {
		t.Fatal("Expected error for non-existent function, got nil")
	}
}

// TestGetProcessPID_WithPID_Integration tests retrieving PID when it's set
func TestIntGetProcessPID_WithPID_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	// Insert a function and set PID
	name := "test-process-get-pid"
	defer func() {
		cleanupTx, _ := db.Pool.Begin(ctx)
		_, _ = cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
		_ = cleanupTx.Commit(ctx)
	}()

	result, err := db.UpsertFunction(ctx, name, "Test function", []byte("binary"), map[string]string{})
	if err != nil {
		t.Fatalf("Failed to insert function: %v", err)
	}

	expectedPID := 54321
	err = db.UpdateProcessPID(ctx, result.ID, &expectedPID)
	if err != nil {
		t.Fatalf("Failed to set PID: %v", err)
	}

	// Retrieve PID
	pid, err := db.GetProcessPID(ctx, result.ID)
	if err != nil {
		t.Fatalf("GetProcessPID failed: %v", err)
	}
	if pid == nil {
		t.Fatal("Expected PID to be set, got nil")
	}
	if *pid != expectedPID {
		t.Errorf("Expected PID %d, got %d", expectedPID, *pid)
	}
}

// TestGetProcessPID_WithoutPID_Integration tests retrieving PID when it's NULL
func TestIntGetProcessPID_WithoutPID_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	// Insert a function without PID
	name := "test-process-no-pid"
	defer func() {
		cleanupTx, _ := db.Pool.Begin(ctx)
		_, _ = cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
		_ = cleanupTx.Commit(ctx)
	}()

	result, err := db.UpsertFunction(ctx, name, "Test function", []byte("binary"), map[string]string{})
	if err != nil {
		t.Fatalf("Failed to insert function: %v", err)
	}

	// Retrieve PID (should be nil)
	pid, err := db.GetProcessPID(ctx, result.ID)
	if err != nil {
		t.Fatalf("GetProcessPID failed: %v", err)
	}
	if pid != nil {
		t.Errorf("Expected PID to be nil, got %d", *pid)
	}
}

// TestGetProcessPID_NonExistentFunction_Integration tests retrieving PID for non-existent function
func TestIntGetProcessPID_NonExistentFunction_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	pid, err := db.GetProcessPID(ctx, 99999)
	if err == nil {
		t.Fatal("Expected error for non-existent function, got nil")
	}
	if pid != nil {
		t.Error("Expected nil PID on error")
	}
	expectedError := "function not found: id=99999"
	if err.Error() != expectedError {
		t.Errorf("Expected error '%s', got '%s'", expectedError, err.Error())
	}
}

// TestIncrementRestartCount_Integration tests incrementing restart count
func TestIntIncrementRestartCount_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	// Insert a function
	name := "test-process-restart"
	defer func() {
		cleanupTx, _ := db.Pool.Begin(ctx)
		_, _ = cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
		_ = cleanupTx.Commit(ctx)
	}()

	result, err := db.UpsertFunction(ctx, name, "Test function", []byte("binary"), map[string]string{})
	if err != nil {
		t.Fatalf("Failed to insert function: %v", err)
	}

	// Increment restart count multiple times
	for i := 1; i <= 3; i++ {
		err = db.IncrementRestartCount(ctx, result.ID)
		if err != nil {
			t.Fatalf("IncrementRestartCount failed on iteration %d: %v", i, err)
		}

		// Verify restart count
		var restartCount int
		err = db.Pool.QueryRow(ctx, "SELECT restart_count FROM function WHERE id = $1", result.ID).Scan(&restartCount)
		if err != nil {
			t.Fatalf("Failed to query restart_count: %v", err)
		}
		if restartCount != i {
			t.Errorf("Expected restart_count %d, got %d", i, restartCount)
		}
	}
}

// TestResetRestartCount_Integration tests resetting restart count to 0
func TestIntResetRestartCount_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	// Insert a function
	name := "test-process-reset"
	defer func() {
		cleanupTx, _ := db.Pool.Begin(ctx)
		_, _ = cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
		_ = cleanupTx.Commit(ctx)
	}()

	result, err := db.UpsertFunction(ctx, name, "Test function", []byte("binary"), map[string]string{})
	if err != nil {
		t.Fatalf("Failed to insert function: %v", err)
	}

	// Increment restart count first
	err = db.IncrementRestartCount(ctx, result.ID)
	if err != nil {
		t.Fatalf("Failed to increment restart count: %v", err)
	}

	// Verify it was incremented
	var restartCount int
	err = db.Pool.QueryRow(ctx, "SELECT restart_count FROM function WHERE id = $1", result.ID).Scan(&restartCount)
	if err != nil {
		t.Fatalf("Failed to query restart_count: %v", err)
	}
	if restartCount != 1 {
		t.Errorf("Expected restart_count 1, got %d", restartCount)
	}

	// Reset restart count
	err = db.ResetRestartCount(ctx, result.ID)
	if err != nil {
		t.Fatalf("ResetRestartCount failed: %v", err)
	}

	// Verify it was reset
	err = db.Pool.QueryRow(ctx, "SELECT restart_count FROM function WHERE id = $1", result.ID).Scan(&restartCount)
	if err != nil {
		t.Fatalf("Failed to query restart_count: %v", err)
	}
	if restartCount != 0 {
		t.Errorf("Expected restart_count 0, got %d", restartCount)
	}
}

// TestClearProcessPID_Integration tests clearing PID and resetting restart count
func TestIntClearProcessPID_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	// Insert a function
	name := "test-process-clear"
	defer func() {
		cleanupTx, _ := db.Pool.Begin(ctx)
		_, _ = cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
		_ = cleanupTx.Commit(ctx)
	}()

	result, err := db.UpsertFunction(ctx, name, "Test function", []byte("binary"), map[string]string{})
	if err != nil {
		t.Fatalf("Failed to insert function: %v", err)
	}

	// Set PID and increment restart count
	pid := 12345
	err = db.UpdateProcessPID(ctx, result.ID, &pid)
	if err != nil {
		t.Fatalf("Failed to set PID: %v", err)
	}
	err = db.IncrementRestartCount(ctx, result.ID)
	if err != nil {
		t.Fatalf("Failed to increment restart count: %v", err)
	}

	// Clear PID
	err = db.ClearProcessPID(ctx, result.ID)
	if err != nil {
		t.Fatalf("ClearProcessPID failed: %v", err)
	}

	// Verify PID is cleared
	retrievedPID, err := db.GetProcessPID(ctx, result.ID)
	if err != nil {
		t.Fatalf("GetProcessPID failed: %v", err)
	}
	if retrievedPID != nil {
		t.Errorf("Expected PID to be nil, got %d", *retrievedPID)
	}

	// Verify restart count is reset
	var restartCount int
	err = db.Pool.QueryRow(ctx, "SELECT restart_count FROM function WHERE id = $1", result.ID).Scan(&restartCount)
	if err != nil {
		t.Fatalf("Failed to query restart_count: %v", err)
	}
	if restartCount != 0 {
		t.Errorf("Expected restart_count 0, got %d", restartCount)
	}
}

// TestSetProcessEnabled_Integration tests setting enabled flag
func TestIntSetProcessEnabled_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	// Insert a function
	name := "test-process-enabled"
	defer func() {
		cleanupTx, _ := db.Pool.Begin(ctx)
		_, _ = cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
		_ = cleanupTx.Commit(ctx)
	}()

	result, err := db.UpsertFunction(ctx, name, "Test function", []byte("binary"), map[string]string{})
	if err != nil {
		t.Fatalf("Failed to insert function: %v", err)
	}

	// Set enabled to true
	err = db.SetProcessEnabled(ctx, result.ID, true)
	if err != nil {
		t.Fatalf("SetProcessEnabled(true) failed: %v", err)
	}

	// Verify enabled is true
	enabled, err := db.GetProcessEnabled(ctx, result.ID)
	if err != nil {
		t.Fatalf("GetProcessEnabled failed: %v", err)
	}
	if enabled == nil {
		t.Fatal("Expected enabled to be set, got nil")
	}
	if !*enabled {
		t.Error("Expected enabled to be true, got false")
	}

	// Set enabled to false
	err = db.SetProcessEnabled(ctx, result.ID, false)
	if err != nil {
		t.Fatalf("SetProcessEnabled(false) failed: %v", err)
	}

	// Verify enabled is false
	enabled, err = db.GetProcessEnabled(ctx, result.ID)
	if err != nil {
		t.Fatalf("GetProcessEnabled failed: %v", err)
	}
	if enabled == nil {
		t.Fatal("Expected enabled to be set, got nil")
	}
	if *enabled {
		t.Error("Expected enabled to be false, got true")
	}
}

// TestGetProcessEnabled_Integration tests retrieving enabled flag
func TestIntGetProcessEnabled_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	// Insert a function (enabled should be NULL initially)
	name := "test-process-get-enabled"
	defer func() {
		cleanupTx, _ := db.Pool.Begin(ctx)
		_, _ = cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
		_ = cleanupTx.Commit(ctx)
	}()

	result, err := db.UpsertFunction(ctx, name, "Test function", []byte("binary"), map[string]string{})
	if err != nil {
		t.Fatalf("Failed to insert function: %v", err)
	}

	// Initially enabled should be nil (NULL in database)
	enabled, err := db.GetProcessEnabled(ctx, result.ID)
	if err != nil {
		t.Fatalf("GetProcessEnabled failed: %v", err)
	}
	if enabled != nil {
		t.Errorf("Expected enabled to be nil initially, got %v", *enabled)
	}

	// Set enabled to true
	err = db.SetProcessEnabled(ctx, result.ID, true)
	if err != nil {
		t.Fatalf("SetProcessEnabled failed: %v", err)
	}

	// Verify enabled is true
	enabled, err = db.GetProcessEnabled(ctx, result.ID)
	if err != nil {
		t.Fatalf("GetProcessEnabled failed: %v", err)
	}
	if enabled == nil {
		t.Fatal("Expected enabled to be set, got nil")
	}
	if !*enabled {
		t.Error("Expected enabled to be true, got false")
	}
}

// TestGetProcessEnabled_NonExistentFunction_Integration tests retrieving enabled for non-existent function
func TestIntGetProcessEnabled_NonExistentFunction_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	enabled, err := db.GetProcessEnabled(ctx, 99999)
	if err == nil {
		t.Fatal("Expected error for non-existent function, got nil")
	}
	if enabled != nil {
		t.Error("Expected nil enabled on error")
	}
	expectedError := "function not found: id=99999"
	if err.Error() != expectedError {
		t.Errorf("Expected error '%s', got '%s'", expectedError, err.Error())
	}
}

// TestGetAllProcessFunctions_Integration tests retrieving all enabled process functions
func TestIntGetAllProcessFunctions_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	// Create multiple functions with different states
	functions := []struct {
		name    string
		pid     *int
		enabled *bool
		envVars map[string]string
	}{
		{"process-enabled-running", intPtr(1001), boolPtr(true), map[string]string{"META_TYPE": "process", "KEY1": "value1"}},
		{"process-enabled-stopped", nil, boolPtr(true), map[string]string{"META_TYPE": "process", "KEY2": "value2"}},
		{"process-null-enabled", intPtr(1003), nil, map[string]string{"META_TYPE": "process", "KEY3": "value3"}},
		{"process-disabled", intPtr(1004), boolPtr(false), map[string]string{"META_TYPE": "process", "KEY4": "value4"}},
		{"regular-function", nil, nil, map[string]string{"KEY5": "value5"}},
	}

	// Clean up after test
	defer func() {
		cleanupTx, _ := db.Pool.Begin(ctx)
		for _, fn := range functions {
			_, _ = cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", fn.name)
		}
		_ = cleanupTx.Commit(ctx)
	}()

	// Insert functions
	for _, fn := range functions {
		result, err := db.UpsertFunction(ctx, fn.name, "Test function", []byte("binary"), fn.envVars)
		if err != nil {
			t.Fatalf("Failed to insert function %s: %v", fn.name, err)
		}

		// Set PID if provided
		if fn.pid != nil {
			err = db.UpdateProcessPID(ctx, result.ID, fn.pid)
			if err != nil {
				t.Fatalf("Failed to set PID for %s: %v", fn.name, err)
			}
		}

		// Set enabled if provided
		if fn.enabled != nil {
			err = db.SetProcessEnabled(ctx, result.ID, *fn.enabled)
			if err != nil {
				t.Fatalf("Failed to set enabled for %s: %v", fn.name, err)
			}
		}
	}

	// Get all process functions
	processFunctions, err := db.GetAllProcessFunctions(ctx)
	if err != nil {
		t.Fatalf("GetAllProcessFunctions failed: %v", err)
	}

	// Should return: process-enabled-running, process-enabled-stopped, process-null-enabled
	// Should NOT return: process-disabled (enabled=false), regular-function (no PID and no enabled flag)
	expectedCount := 3
	if len(processFunctions) != expectedCount {
		t.Errorf("Expected %d process functions, got %d", expectedCount, len(processFunctions))
	}

	// Verify each returned function
	functionMap := make(map[string]bool)
	for _, pf := range processFunctions {
		functionMap[pf.Name] = true

		// Verify structure
		if pf.ID <= 0 {
			t.Errorf("Expected function ID > 0 for %s, got %d", pf.Name, pf.ID)
		}
		if pf.Name == "" {
			t.Error("Expected function name to be set")
		}
		if pf.Binary == nil {
			t.Errorf("Expected binary to be set for %s", pf.Name)
		}
		if pf.EnvVars == nil {
			t.Errorf("Expected envVars to be set for %s", pf.Name)
		}
	}

	// Verify expected functions are present
	expectedFunctions := []string{"process-enabled-running", "process-enabled-stopped", "process-null-enabled"}
	for _, expectedName := range expectedFunctions {
		if !functionMap[expectedName] {
			t.Errorf("Expected function %s to be in results", expectedName)
		}
	}

	// Verify disabled function is NOT present
	if functionMap["process-disabled"] {
		t.Error("Expected process-disabled to NOT be in results")
	}

	// Verify regular function is NOT present
	if functionMap["regular-function"] {
		t.Error("Expected regular-function to NOT be in results")
	}
}

// TestGetAllProcessFunctions_EmptyResult_Integration tests GetAllProcessFunctions with no processes
func TestIntGetAllProcessFunctions_EmptyResult_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	// Insert a regular function (not a process)
	name := "regular-function"
	defer func() {
		cleanupTx, _ := db.Pool.Begin(ctx)
		_, _ = cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
		_ = cleanupTx.Commit(ctx)
	}()

	_, err := db.UpsertFunction(ctx, name, "Test function", []byte("binary"), map[string]string{})
	if err != nil {
		t.Fatalf("Failed to insert function: %v", err)
	}

	// Get all process functions (should be empty)
	processFunctions, err := db.GetAllProcessFunctions(ctx)
	if err != nil {
		t.Fatalf("GetAllProcessFunctions failed: %v", err)
	}

	if len(processFunctions) != 0 {
		t.Errorf("Expected 0 process functions, got %d", len(processFunctions))
	}
}

// TestGetAllFunctions_Integration tests retrieving all functions with process status
func TestIntGetAllFunctions_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	// Create multiple functions with different states
	functions := []struct {
		name    string
		pid     *int
		enabled *bool
	}{
		{"process-running", intPtr(2001), boolPtr(true)},
		{"process-stopped", nil, boolPtr(true)},
		{"process-null", intPtr(2003), nil},
		{"process-disabled", nil, boolPtr(false)},
		{"regular-func", nil, nil},
	}

	// Clean up after test
	defer func() {
		cleanupTx, _ := db.Pool.Begin(ctx)
		for _, fn := range functions {
			_, _ = cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", fn.name)
		}
		_ = cleanupTx.Commit(ctx)
	}()

	// Insert functions with appropriate env vars
	envVarsMap := map[string]map[string]string{
		"process-running":  {"META_TYPE": "process"},
		"process-stopped":  {"META_TYPE": "process"},
		"process-null":     {"META_TYPE": "process"},
		"process-disabled": {"META_TYPE": "process"},
		"regular-func":     {},
	}

	for _, fn := range functions {
		envVars := envVarsMap[fn.name]
		if envVars == nil {
			envVars = map[string]string{}
		}
		result, err := db.UpsertFunction(ctx, fn.name, "Test function", []byte("binary"), envVars)
		if err != nil {
			t.Fatalf("Failed to insert function %s: %v", fn.name, err)
		}

		// Set PID if provided
		if fn.pid != nil {
			err = db.UpdateProcessPID(ctx, result.ID, fn.pid)
			if err != nil {
				t.Fatalf("Failed to set PID for %s: %v", fn.name, err)
			}
		}

		// Set enabled if provided
		if fn.enabled != nil {
			err = db.SetProcessEnabled(ctx, result.ID, *fn.enabled)
			if err != nil {
				t.Fatalf("Failed to set enabled for %s: %v", fn.name, err)
			}
		}
	}

	// Get all functions
	allFunctions, err := db.GetAllFunctions(ctx)
	if err != nil {
		t.Fatalf("GetAllFunctions failed: %v", err)
	}

	// Should return all 5 functions
	if len(allFunctions) != len(functions) {
		t.Errorf("Expected %d functions, got %d", len(functions), len(allFunctions))
	}

	// Create a map for easier lookup
	functionMap := make(map[string]FunctionOverview)
	for _, fo := range allFunctions {
		functionMap[fo.Name] = fo
	}

	// Verify process-running
	fo := functionMap["process-running"]
	if !fo.IsProcess {
		t.Error("Expected process-running to be a process")
	}
	if fo.ProcessStatus == nil {
		t.Fatal("Expected ProcessStatus to be set for process-running")
	}
	if !fo.ProcessStatus.Enabled {
		t.Error("Expected process-running to be enabled")
	}
	if !fo.ProcessStatus.Running {
		t.Error("Expected process-running to be running")
	}

	// Verify process-stopped
	fo = functionMap["process-stopped"]
	if !fo.IsProcess {
		t.Error("Expected process-stopped to be a process")
	}
	if fo.ProcessStatus == nil {
		t.Fatal("Expected ProcessStatus to be set for process-stopped")
	}
	if !fo.ProcessStatus.Enabled {
		t.Error("Expected process-stopped to be enabled")
	}
	if fo.ProcessStatus.Running {
		t.Error("Expected process-stopped to NOT be running")
	}

	// Verify process-null (NULL enabled means enabled)
	fo = functionMap["process-null"]
	if !fo.IsProcess {
		t.Error("Expected process-null to be a process")
	}
	if fo.ProcessStatus == nil {
		t.Fatal("Expected ProcessStatus to be set for process-null")
	}
	if !fo.ProcessStatus.Enabled {
		t.Error("Expected process-null to be enabled (NULL means enabled)")
	}
	if !fo.ProcessStatus.Running {
		t.Error("Expected process-null to be running")
	}

	// Verify process-disabled
	fo = functionMap["process-disabled"]
	if !fo.IsProcess {
		t.Error("Expected process-disabled to be a process")
	}
	if fo.ProcessStatus == nil {
		t.Fatal("Expected ProcessStatus to be set for process-disabled")
	}
	if fo.ProcessStatus.Enabled {
		t.Error("Expected process-disabled to NOT be enabled")
	}

	// Verify regular-func
	fo = functionMap["regular-func"]
	if fo.IsProcess {
		t.Error("Expected regular-func to NOT be a process")
	}
	if fo.ProcessStatus != nil {
		t.Error("Expected ProcessStatus to be nil for regular-func")
	}
}

// Helper functions for tests
func intPtr(i int) *int {
	return &i
}

func boolPtr(b bool) *bool {
	return &b
}

