// Mocking strategy:
// - Database: Mocked (using mockProcessManager interface)
// - ProcessRunner: Mocked (using mockProcessRunner interface)

package processmanager

import (
	"context"
	"errors"
	"testing"

	"trezo-funk/internal/database"
)

func TestUnitStartProcess_Success(t *testing.T) {
	metadata := &database.FunctionMetadata{ID: 123}
	binary := []byte("test-binary")
	envVars := map[string]string{"META_TYPE": "process", "KEY": "value"}

	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return metadata, nil
		},
		getProcessPIDFunc: func(ctx context.Context, functionID int) (*int, error) {
			return nil, nil // Not running
		},
		getProcessEnabledFunc: func(ctx context.Context, functionID int) (*bool, error) {
			enabled := true
			return &enabled, nil
		},
		getFunctionBinaryFunc: func(ctx context.Context, id int) ([]byte, error) {
			return binary, nil
		},
		getFunctionEnvVarsFunc: func(ctx context.Context, id int) (map[string]string, error) {
			return envVars, nil
		},
		resetRestartCountFunc: func(ctx context.Context, functionID int) error {
			return nil
		},
	}

	startCalled := false
	mockRunner := &mockProcessRunner{
		startProcessFunc: func(ctx context.Context, functionID int, functionName string, binaryData []byte, envVars map[string]string) error {
			startCalled = true
			if functionID != 123 {
				t.Errorf("Expected functionID 123, got %d", functionID)
			}
			if functionName != "test-function" {
				t.Errorf("Expected functionName 'test-function', got '%s'", functionName)
			}
			if envVars["META_TYPE"] != "process" {
				t.Error("Expected META_TYPE=process in env vars")
			}
			return nil
		},
	}

	service := New(mockDB, mockRunner)
	result, err := service.StartProcess(context.Background(), "test-function")

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Fatal("Expected non-nil result")
	}
	if !result.Started {
		t.Error("Expected Started to be true")
	}
	if !startCalled {
		t.Error("Expected StartProcess to be called")
	}
}

func TestUnitStartProcess_FunctionNotFound(t *testing.T) {
	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return nil, errors.New("function not found")
		},
	}

	mockRunner := &mockProcessRunner{}
	service := New(mockDB, mockRunner)
	result, err := service.StartProcess(context.Background(), "nonexistent")

	if err == nil {
		t.Fatal("Expected error")
	}
	if result != nil {
		t.Error("Expected nil result")
	}
	if pmErr, ok := err.(*ProcessManagementError); !ok || pmErr.Type != "NotFound" {
		t.Errorf("Expected NotFound error, got %v", err)
	}
}

func TestUnitStartProcess_AlreadyRunning(t *testing.T) {
	metadata := &database.FunctionMetadata{ID: 123}
	pid := 4567

	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return metadata, nil
		},
		getProcessPIDFunc: func(ctx context.Context, functionID int) (*int, error) {
			return &pid, nil // Already running
		},
		getProcessEnabledFunc: func(ctx context.Context, functionID int) (*bool, error) {
			enabled := true
			return &enabled, nil
		},
	}

	mockRunner := &mockProcessRunner{}
	service := New(mockDB, mockRunner)
	result, err := service.StartProcess(context.Background(), "test-function")

	if err == nil {
		t.Fatal("Expected error")
	}
	if result != nil {
		t.Error("Expected nil result")
	}
	if pmErr, ok := err.(*ProcessManagementError); !ok || pmErr.Type != "InvalidOperation" {
		t.Errorf("Expected InvalidOperation error, got %v", err)
	}
}

func TestUnitStartProcess_Disabled(t *testing.T) {
	metadata := &database.FunctionMetadata{ID: 123}

	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return metadata, nil
		},
		getProcessPIDFunc: func(ctx context.Context, functionID int) (*int, error) {
			return nil, nil // Not running
		},
		getProcessEnabledFunc: func(ctx context.Context, functionID int) (*bool, error) {
			enabled := false
			return &enabled, nil // Disabled
		},
	}

	mockRunner := &mockProcessRunner{}
	service := New(mockDB, mockRunner)
	result, err := service.StartProcess(context.Background(), "test-function")

	if err == nil {
		t.Fatal("Expected error")
	}
	if result != nil {
		t.Error("Expected nil result")
	}
	if pmErr, ok := err.(*ProcessManagementError); !ok || pmErr.Type != "InvalidOperation" {
		t.Errorf("Expected InvalidOperation error, got %v", err)
	}
}

func TestUnitStartProcess_GetBinaryError(t *testing.T) {
	metadata := &database.FunctionMetadata{ID: 123}

	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return metadata, nil
		},
		getProcessPIDFunc: func(ctx context.Context, functionID int) (*int, error) {
			return nil, nil // Not running
		},
		getProcessEnabledFunc: func(ctx context.Context, functionID int) (*bool, error) {
			enabled := true
			return &enabled, nil
		},
		getFunctionBinaryFunc: func(ctx context.Context, id int) ([]byte, error) {
			return nil, errors.New("database connection failed")
		},
	}

	mockRunner := &mockProcessRunner{}
	service := New(mockDB, mockRunner)
	result, err := service.StartProcess(context.Background(), "test-function")

	if err == nil {
		t.Fatal("Expected error")
	}
	if result != nil {
		t.Error("Expected nil result")
	}
	if pmErr, ok := err.(*ProcessManagementError); !ok || pmErr.Type != "Database" {
		t.Errorf("Expected Database error, got %v", err)
	}
}

func TestUnitStartProcess_GetEnvVarsError(t *testing.T) {
	metadata := &database.FunctionMetadata{ID: 123}
	binary := []byte("test-binary")

	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return metadata, nil
		},
		getProcessPIDFunc: func(ctx context.Context, functionID int) (*int, error) {
			return nil, nil // Not running
		},
		getProcessEnabledFunc: func(ctx context.Context, functionID int) (*bool, error) {
			enabled := true
			return &enabled, nil
		},
		getFunctionBinaryFunc: func(ctx context.Context, id int) ([]byte, error) {
			return binary, nil
		},
		getFunctionEnvVarsFunc: func(ctx context.Context, id int) (map[string]string, error) {
			return nil, errors.New("database connection failed")
		},
	}

	mockRunner := &mockProcessRunner{}
	service := New(mockDB, mockRunner)
	result, err := service.StartProcess(context.Background(), "test-function")

	if err == nil {
		t.Fatal("Expected error")
	}
	if result != nil {
		t.Error("Expected nil result")
	}
	if pmErr, ok := err.(*ProcessManagementError); !ok || pmErr.Type != "Database" {
		t.Errorf("Expected Database error, got %v", err)
	}
}

func TestUnitStartProcess_EnsureProcessEnabledError(t *testing.T) {
	metadata := &database.FunctionMetadata{ID: 123}
	binary := []byte("test-binary")
	envVars := map[string]string{"KEY": "value"}

	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return metadata, nil
		},
		getProcessPIDFunc: func(ctx context.Context, functionID int) (*int, error) {
			return nil, nil // Not running
		},
		getProcessEnabledFunc: func(ctx context.Context, functionID int) (*bool, error) {
			// First call returns nil (process not enabled yet)
			// Second call (in ensureProcessEnabled) returns error
			return nil, errors.New("database connection failed")
		},
		getFunctionBinaryFunc: func(ctx context.Context, id int) ([]byte, error) {
			return binary, nil
		},
		getFunctionEnvVarsFunc: func(ctx context.Context, id int) (map[string]string, error) {
			return envVars, nil
		},
		setProcessEnabledFunc: func(ctx context.Context, functionID int, enabled bool) error {
			return errors.New("database connection failed")
		},
	}

	mockRunner := &mockProcessRunner{}
	service := New(mockDB, mockRunner)
	result, err := service.StartProcess(context.Background(), "test-function")

	if err == nil {
		t.Fatal("Expected error")
	}
	if result != nil {
		t.Error("Expected nil result")
	}
	if pmErr, ok := err.(*ProcessManagementError); !ok || pmErr.Type != "Database" {
		t.Errorf("Expected Database error, got %v", err)
	}
}

func TestUnitStartProcess_ResetRestartCountError(t *testing.T) {
	metadata := &database.FunctionMetadata{ID: 123}
	binary := []byte("test-binary")
	envVars := map[string]string{"KEY": "value"}

	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return metadata, nil
		},
		getProcessPIDFunc: func(ctx context.Context, functionID int) (*int, error) {
			return nil, nil // Not running
		},
		getProcessEnabledFunc: func(ctx context.Context, functionID int) (*bool, error) {
			enabled := true
			return &enabled, nil
		},
		getFunctionBinaryFunc: func(ctx context.Context, id int) ([]byte, error) {
			return binary, nil
		},
		getFunctionEnvVarsFunc: func(ctx context.Context, id int) (map[string]string, error) {
			return envVars, nil
		},
		resetRestartCountFunc: func(ctx context.Context, functionID int) error {
			return errors.New("database connection failed")
		},
	}

	mockRunner := &mockProcessRunner{}
	service := New(mockDB, mockRunner)
	result, err := service.StartProcess(context.Background(), "test-function")

	if err == nil {
		t.Fatal("Expected error")
	}
	if result != nil {
		t.Error("Expected nil result")
	}
	if pmErr, ok := err.(*ProcessManagementError); !ok || pmErr.Type != "Database" {
		t.Errorf("Expected Database error, got %v", err)
	}
}

func TestUnitStartProcess_RunnerError(t *testing.T) {
	metadata := &database.FunctionMetadata{ID: 123}
	binary := []byte("test-binary")
	envVars := map[string]string{"KEY": "value"}

	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return metadata, nil
		},
		getProcessPIDFunc: func(ctx context.Context, functionID int) (*int, error) {
			return nil, nil // Not running
		},
		getProcessEnabledFunc: func(ctx context.Context, functionID int) (*bool, error) {
			enabled := true
			return &enabled, nil
		},
		getFunctionBinaryFunc: func(ctx context.Context, id int) ([]byte, error) {
			return binary, nil
		},
		getFunctionEnvVarsFunc: func(ctx context.Context, id int) (map[string]string, error) {
			return envVars, nil
		},
		resetRestartCountFunc: func(ctx context.Context, functionID int) error {
			return nil
		},
	}

	mockRunner := &mockProcessRunner{
		startProcessFunc: func(ctx context.Context, functionID int, functionName string, binaryData []byte, envVars map[string]string) error {
			return errors.New("failed to start process")
		},
	}

	service := New(mockDB, mockRunner)
	result, err := service.StartProcess(context.Background(), "test-function")

	if err == nil {
		t.Fatal("Expected error")
	}
	if result != nil {
		t.Error("Expected nil result")
	}
	if pmErr, ok := err.(*ProcessManagementError); !ok || pmErr.Type != "Process" {
		t.Errorf("Expected Process error, got %v", err)
	}
}

func TestUnitValidateProcessCanStart_GetPIDError(t *testing.T) {
	metadata := &database.FunctionMetadata{ID: 123}

	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return metadata, nil
		},
		getProcessPIDFunc: func(ctx context.Context, functionID int) (*int, error) {
			return nil, errors.New("database connection failed")
		},
	}

	mockRunner := &mockProcessRunner{}
	service := New(mockDB, mockRunner)

	// validateProcessCanStart is private, so we test it through StartProcess
	// but we can verify the error type
	result, err := service.StartProcess(context.Background(), "test-function")

	if err == nil {
		t.Fatal("Expected error")
	}
	if result != nil {
		t.Error("Expected nil result")
	}
	if pmErr, ok := err.(*ProcessManagementError); !ok || pmErr.Type != "Database" {
		t.Errorf("Expected Database error, got %v", err)
	}
}

func TestUnitValidateProcessCanStart_GetEnabledError(t *testing.T) {
	metadata := &database.FunctionMetadata{ID: 123}

	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return metadata, nil
		},
		getProcessPIDFunc: func(ctx context.Context, functionID int) (*int, error) {
			return nil, nil // Not running
		},
		getProcessEnabledFunc: func(ctx context.Context, functionID int) (*bool, error) {
			return nil, errors.New("database connection failed")
		},
	}

	mockRunner := &mockProcessRunner{}
	service := New(mockDB, mockRunner)
	result, err := service.StartProcess(context.Background(), "test-function")

	if err == nil {
		t.Fatal("Expected error")
	}
	if result != nil {
		t.Error("Expected nil result")
	}
	if pmErr, ok := err.(*ProcessManagementError); !ok || pmErr.Type != "Database" {
		t.Errorf("Expected Database error, got %v", err)
	}
}

func TestUnitGetProcessResources_BinaryError(t *testing.T) {
	metadata := &database.FunctionMetadata{ID: 123}

	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return metadata, nil
		},
		getProcessPIDFunc: func(ctx context.Context, functionID int) (*int, error) {
			return nil, nil // Not running
		},
		getProcessEnabledFunc: func(ctx context.Context, functionID int) (*bool, error) {
			enabled := true
			return &enabled, nil
		},
		getFunctionBinaryFunc: func(ctx context.Context, id int) ([]byte, error) {
			return nil, errors.New("database connection failed")
		},
	}

	mockRunner := &mockProcessRunner{}
	service := New(mockDB, mockRunner)
	result, err := service.StartProcess(context.Background(), "test-function")

	if err == nil {
		t.Fatal("Expected error")
	}
	if result != nil {
		t.Error("Expected nil result")
	}
	if pmErr, ok := err.(*ProcessManagementError); !ok || pmErr.Type != "Database" {
		t.Errorf("Expected Database error, got %v", err)
	}
}

func TestUnitGetProcessResources_EnvVarsError(t *testing.T) {
	metadata := &database.FunctionMetadata{ID: 123}
	binary := []byte("test-binary")

	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return metadata, nil
		},
		getProcessPIDFunc: func(ctx context.Context, functionID int) (*int, error) {
			return nil, nil // Not running
		},
		getProcessEnabledFunc: func(ctx context.Context, functionID int) (*bool, error) {
			enabled := true
			return &enabled, nil
		},
		getFunctionBinaryFunc: func(ctx context.Context, id int) ([]byte, error) {
			return binary, nil
		},
		getFunctionEnvVarsFunc: func(ctx context.Context, id int) (map[string]string, error) {
			return nil, errors.New("database connection failed")
		},
	}

	mockRunner := &mockProcessRunner{}
	service := New(mockDB, mockRunner)
	result, err := service.StartProcess(context.Background(), "test-function")

	if err == nil {
		t.Fatal("Expected error")
	}
	if result != nil {
		t.Error("Expected nil result")
	}
	if pmErr, ok := err.(*ProcessManagementError); !ok || pmErr.Type != "Database" {
		t.Errorf("Expected Database error, got %v", err)
	}
}

func TestUnitEnsureProcessEnabled_SetEnabledError(t *testing.T) {
	metadata := &database.FunctionMetadata{ID: 123}
	binary := []byte("test-binary")
	envVars := map[string]string{"KEY": "value"}

	// Test scenario: enabled is nil, so SetProcessEnabled is called and fails
	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return metadata, nil
		},
		getProcessPIDFunc: func(ctx context.Context, functionID int) (*int, error) {
			return nil, nil
		},
		getProcessEnabledFunc: func(ctx context.Context, functionID int) (*bool, error) {
			// Returns nil (not set yet) to trigger SetProcessEnabled
			return nil, nil
		},
		getFunctionBinaryFunc: func(ctx context.Context, id int) ([]byte, error) {
			return binary, nil
		},
		getFunctionEnvVarsFunc: func(ctx context.Context, id int) (map[string]string, error) {
			return envVars, nil
		},
		setProcessEnabledFunc: func(ctx context.Context, functionID int, enabled bool) error {
			return errors.New("database connection failed")
		},
		resetRestartCountFunc: func(ctx context.Context, functionID int) error {
			return nil
		},
	}

	mockRunner := &mockProcessRunner{}
	service := New(mockDB, mockRunner)
	result, err := service.StartProcess(context.Background(), "test-function")

	if err == nil {
		t.Fatal("Expected error")
	}
	if result != nil {
		t.Error("Expected nil result")
	}
	if pmErr, ok := err.(*ProcessManagementError); !ok || pmErr.Type != "Database" {
		t.Errorf("Expected Database error, got %v", err)
	}
}


