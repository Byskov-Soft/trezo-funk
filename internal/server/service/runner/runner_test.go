// Mocking strategy:
// - Database: Mocked (using mockFunctionRepository interface)
// - File operations: Real (actual file system operations for binary execution)

package runner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"trezo-funk/internal/config"
	"trezo-funk/internal/database"
)

// mockFunctionRepository is a mock implementation of FunctionRepository for testing.
type mockFunctionRepository struct {
	getMetadataFunc func(ctx context.Context, name string) (*database.FunctionMetadata, error)
	getBinaryFunc   func(ctx context.Context, id int) ([]byte, error)
	getEnvVarsFunc  func(ctx context.Context, id int) (map[string]string, error)
}

func (m *mockFunctionRepository) GetFunctionMetadata(ctx context.Context, name string) (*database.FunctionMetadata, error) {
	if m.getMetadataFunc != nil {
		return m.getMetadataFunc(ctx, name)
	}
	return nil, errors.New("mock not configured")
}

func (m *mockFunctionRepository) GetFunctionBinary(ctx context.Context, id int) ([]byte, error) {
	if m.getBinaryFunc != nil {
		return m.getBinaryFunc(ctx, id)
	}
	return nil, errors.New("mock not configured")
}

func (m *mockFunctionRepository) GetFunctionEnvVars(ctx context.Context, id int) (map[string]string, error) {
	if m.getEnvVarsFunc != nil {
		return m.getEnvVarsFunc(ctx, id)
	}
	return nil, errors.New("mock not configured")
}

func TestUnitRun_Success(t *testing.T) {
	// Create a simple test binary that writes JSON to SRV_JSON_OUT file
	testBinary := createTestBinary(t, `#!/bin/sh
echo '{"result":"success","input":"$1"}' > "$SRV_JSON_OUT"
`)
	defer os.Remove(testBinary)

	metadata := &database.FunctionMetadata{
		ID:        1,
		UpdatedAt: time.Now(),
	}

	mockDB := &mockFunctionRepository{
		getMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			if name != "test-function" {
				t.Errorf("Expected name 'test-function', got '%s'", name)
			}
			return metadata, nil
		},
		getBinaryFunc: func(ctx context.Context, id int) ([]byte, error) {
			if id != 1 {
				t.Errorf("Expected ID 1, got %d", id)
			}
			return os.ReadFile(testBinary)
		},
		getEnvVarsFunc: func(ctx context.Context, id int) (map[string]string, error) {
			return map[string]string{"ENV_VAR": "test_value"}, nil
		},
	}

	runner := NewFunctionRunner(mockDB, createTestConfig(), nil)

	requestData := map[string]interface{}{
		"data": map[string]interface{}{
			"key": "value",
		},
	}

	result, err := runner.Run(context.Background(), "test-function", requestData, "")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Fatal("Expected non-nil result")
	}

	// Verify output is valid JSON
	var outputJSON map[string]interface{}
	if err := json.Unmarshal([]byte(result.Output), &outputJSON); err != nil {
		t.Errorf("Expected valid JSON output, got error: %v", err)
	}
}

func TestUnitRun_NodeRuntimeSuccess(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node runtime not available in PATH")
	}

	testBundle := createTestBinary(t, `const fs = require("fs");
const inputPath = process.argv[2];
const input = JSON.parse(fs.readFileSync(inputPath, "utf8"));
const payload = { result: "node-success", input };
fs.writeFileSync(process.env.SRV_JSON_OUT, JSON.stringify(payload));
`)
	defer os.Remove(testBundle)

	metadata := &database.FunctionMetadata{
		ID:        42,
		UpdatedAt: time.Now(),
	}

	mockDB := &mockFunctionRepository{
		getMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return metadata, nil
		},
		getBinaryFunc: func(ctx context.Context, id int) ([]byte, error) {
			if id != 42 {
				t.Fatalf("Expected ID 42, got %d", id)
			}
			return os.ReadFile(testBundle)
		},
		getEnvVarsFunc: func(ctx context.Context, id int) (map[string]string, error) {
			return map[string]string{
				"META_RUNTIME": "node",
			}, nil
		},
	}

	runner := NewFunctionRunner(mockDB, createTestConfig(), nil)
	requestData := map[string]interface{}{
		"data": map[string]interface{}{
			"msg": "hello from node",
		},
	}

	result, err := runner.Run(context.Background(), "test-function", requestData, "")
	if err != nil {
		t.Fatalf("Expected no error for node runtime, got %v", err)
	}

	var output map[string]interface{}
	if err := json.Unmarshal([]byte(result.Output), &output); err != nil {
		t.Fatalf("Expected valid JSON output, got %v", err)
	}
	if output["result"] != "node-success" {
		t.Fatalf("Expected result=node-success, got %v", output["result"])
	}
}

func TestUnitClientErrorStatus(t *testing.T) {
	// Real processes, because exec.ExitError cannot be constructed with a chosen exit code
	for code, want := range map[int]int{1: 0, 99: 0, 100: 400, 101: 401, 199: 499, 200: 0} {
		err := exec.Command("sh", "-c", fmt.Sprintf("exit %d", code)).Run()
		if got := clientErrorStatus(err); got != want {
			t.Errorf("exit %d: status %d, want %d", code, got, want)
		}
	}
}

func TestUnitRun_FunctionNotFound(t *testing.T) {
	mockDB := &mockFunctionRepository{
		getMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return nil, errors.New("function not found: non-existent")
		},
	}

	runner := NewFunctionRunner(mockDB, createTestConfig(), nil)

	requestData := map[string]interface{}{
		"data": map[string]interface{}{"key": "value"},
	}

	result, err := runner.Run(context.Background(), "non-existent", requestData, "")
	if err == nil {
		t.Fatal("Expected error for non-existent function, got nil")
	}
	if result != nil {
		t.Error("Expected nil result on error")
	}

	execErr, ok := err.(*ExecutionError)
	if !ok {
		t.Fatalf("Expected ExecutionError, got %T", err)
	}
	if execErr.Type != "NotFound" {
		t.Errorf("Expected error type 'NotFound', got '%s'", execErr.Type)
	}
}

func TestUnitRun_MissingDataField(t *testing.T) {
	mockDB := &mockFunctionRepository{
		getMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return &database.FunctionMetadata{
				ID:        1,
				UpdatedAt: time.Now(),
			}, nil
		},
		getBinaryFunc: func(ctx context.Context, id int) ([]byte, error) {
			return []byte("binary data"), nil
		},
	}

	runner := NewFunctionRunner(mockDB, createTestConfig(), nil)

	// Request without "data" field
	requestData := map[string]interface{}{
		"other": "field",
	}

	result, err := runner.Run(context.Background(), "test-function", requestData, "")
	if err == nil {
		t.Fatal("Expected error for missing data field, got nil")
	}
	if result != nil {
		t.Error("Expected nil result on error")
	}

	execErr, ok := err.(*ExecutionError)
	if !ok {
		t.Fatalf("Expected ExecutionError, got %T", err)
	}
	if execErr.Type != "Validation" {
		t.Errorf("Expected error type 'Validation', got '%s'", execErr.Type)
	}
}

func TestUnitRun_DatabaseError(t *testing.T) {
	mockDB := &mockFunctionRepository{
		getMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return nil, errors.New("database connection failed")
		},
	}

	runner := NewFunctionRunner(mockDB, createTestConfig(), nil)

	requestData := map[string]interface{}{
		"data": map[string]interface{}{"key": "value"},
	}

	result, err := runner.Run(context.Background(), "test-function", requestData, "")
	if err == nil {
		t.Fatal("Expected error for database failure, got nil")
	}
	if result != nil {
		t.Error("Expected nil result on error")
	}

	execErr, ok := err.(*ExecutionError)
	if !ok {
		t.Fatalf("Expected ExecutionError, got %T", err)
	}
	if execErr.Type != "Database" {
		t.Errorf("Expected error type 'Database', got '%s'", execErr.Type)
	}
}

// createTestConfig creates a test configuration with default values.
func createTestConfig() *config.Config {
	return &config.Config{
		Server: config.ServerConfig{
			FunctionExecutionTimeout: 30 * time.Second,
			Port:                     8080,
		},
	}
}

// createTestBinary creates a temporary executable file with the given content.
func createTestBinary(t *testing.T, content string) string {
	tmpFile := filepath.Join(t.TempDir(), "test-binary")
	if err := os.WriteFile(tmpFile, []byte(content), 0755); err != nil {
		t.Fatalf("Failed to create test binary: %v", err)
	}
	return tmpFile
}
