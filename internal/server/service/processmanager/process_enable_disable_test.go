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

func TestUnitDisableProcess_Success(t *testing.T) {
	metadata := &database.FunctionMetadata{ID: 123}
	pid := 4567

	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return metadata, nil
		},
		getProcessPIDFunc: func(ctx context.Context, functionID int) (*int, error) {
			return &pid, nil // Has PID, so it's a process
		},
		getFunctionEnvVarsFunc: func(ctx context.Context, id int) (map[string]string, error) {
			return map[string]string{"META_TYPE": "process"}, nil
		},
		setProcessEnabledFunc: func(ctx context.Context, functionID int, enabled bool) error {
			if enabled {
				t.Error("Expected enabled=false")
			}
			return nil
		},
	}

	mockRunner := &mockProcessRunner{}
	service := New(mockDB, mockRunner)
	result, err := service.DisableProcess(context.Background(), "test-function")

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Fatal("Expected non-nil result")
	}
	if !result.Success {
		t.Error("Expected Success to be true")
	}
}

func TestUnitEnableProcess_Success(t *testing.T) {
	metadata := &database.FunctionMetadata{ID: 123}
	enabled := false

	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return metadata, nil
		},
		getProcessPIDFunc: func(ctx context.Context, functionID int) (*int, error) {
			return nil, nil
		},
		getProcessEnabledFunc: func(ctx context.Context, functionID int) (*bool, error) {
			return &enabled, nil // Has enabled flag, so it's a process
		},
		getFunctionEnvVarsFunc: func(ctx context.Context, id int) (map[string]string, error) {
			return map[string]string{"META_TYPE": "process"}, nil
		},
		setProcessEnabledFunc: func(ctx context.Context, functionID int, enabled bool) error {
			if !enabled {
				t.Error("Expected enabled=true")
			}
			return nil
		},
	}

	mockRunner := &mockProcessRunner{}
	service := New(mockDB, mockRunner)
	result, err := service.EnableProcess(context.Background(), "test-function")

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Fatal("Expected non-nil result")
	}
	if !result.Success {
		t.Error("Expected Success to be true")
	}
}

func TestUnitDisableProcess_FunctionNotFound(t *testing.T) {
	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return nil, errors.New("function not found")
		},
	}

	mockRunner := &mockProcessRunner{}
	service := New(mockDB, mockRunner)
	result, err := service.DisableProcess(context.Background(), "nonexistent")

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

func TestUnitDisableProcess_NotAProcess(t *testing.T) {
	metadata := &database.FunctionMetadata{ID: 123}

	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return metadata, nil
		},
		getProcessPIDFunc: func(ctx context.Context, functionID int) (*int, error) {
			return nil, nil // No PID
		},
		getProcessEnabledFunc: func(ctx context.Context, functionID int) (*bool, error) {
			return nil, nil // No enabled flag - not a process
		},
		getFunctionEnvVarsFunc: func(ctx context.Context, id int) (map[string]string, error) {
			return map[string]string{"META_TYPE": "default"}, nil // Not a process
		},
	}

	mockRunner := &mockProcessRunner{}
	service := New(mockDB, mockRunner)
	result, err := service.DisableProcess(context.Background(), "test-function")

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

func TestUnitDisableProcess_SetEnabledError(t *testing.T) {
	metadata := &database.FunctionMetadata{ID: 123}
	pid := 4567

	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return metadata, nil
		},
		getProcessPIDFunc: func(ctx context.Context, functionID int) (*int, error) {
			return &pid, nil // Has PID, so it's a process
		},
		getFunctionEnvVarsFunc: func(ctx context.Context, id int) (map[string]string, error) {
			return map[string]string{"META_TYPE": "process"}, nil
		},
		setProcessEnabledFunc: func(ctx context.Context, functionID int, enabled bool) error {
			return errors.New("database connection failed")
		},
	}

	mockRunner := &mockProcessRunner{}
	service := New(mockDB, mockRunner)
	result, err := service.DisableProcess(context.Background(), "test-function")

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

func TestUnitEnableProcess_FunctionNotFound(t *testing.T) {
	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return nil, errors.New("function not found")
		},
	}

	mockRunner := &mockProcessRunner{}
	service := New(mockDB, mockRunner)
	result, err := service.EnableProcess(context.Background(), "nonexistent")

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

func TestUnitEnableProcess_NotAProcess(t *testing.T) {
	metadata := &database.FunctionMetadata{ID: 123}

	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return metadata, nil
		},
		getProcessPIDFunc: func(ctx context.Context, functionID int) (*int, error) {
			return nil, nil // No PID
		},
		getProcessEnabledFunc: func(ctx context.Context, functionID int) (*bool, error) {
			return nil, nil // No enabled flag - not a process
		},
		getFunctionEnvVarsFunc: func(ctx context.Context, id int) (map[string]string, error) {
			return map[string]string{"META_TYPE": "default"}, nil // Not a process
		},
	}

	mockRunner := &mockProcessRunner{}
	service := New(mockDB, mockRunner)
	result, err := service.EnableProcess(context.Background(), "test-function")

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

func TestUnitEnableProcess_SetEnabledError(t *testing.T) {
	metadata := &database.FunctionMetadata{ID: 123}
	enabled := false

	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return metadata, nil
		},
		getProcessPIDFunc: func(ctx context.Context, functionID int) (*int, error) {
			return nil, nil
		},
		getProcessEnabledFunc: func(ctx context.Context, functionID int) (*bool, error) {
			return &enabled, nil // Has enabled flag, so it's a process
		},
		getFunctionEnvVarsFunc: func(ctx context.Context, id int) (map[string]string, error) {
			return map[string]string{"META_TYPE": "process"}, nil
		},
		setProcessEnabledFunc: func(ctx context.Context, functionID int, enabled bool) error {
			return errors.New("database connection failed")
		},
	}

	mockRunner := &mockProcessRunner{}
	service := New(mockDB, mockRunner)
	result, err := service.EnableProcess(context.Background(), "test-function")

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

func TestUnitValidateProcessExists_WithPID(t *testing.T) {
	metadata := &database.FunctionMetadata{ID: 123}
	pid := 4567

	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return metadata, nil
		},
		getProcessPIDFunc: func(ctx context.Context, functionID int) (*int, error) {
			return &pid, nil // Has PID, so it's a process
		},
		getFunctionEnvVarsFunc: func(ctx context.Context, id int) (map[string]string, error) {
			return map[string]string{"META_TYPE": "process"}, nil
		},
		setProcessEnabledFunc: func(ctx context.Context, functionID int, enabled bool) error {
			return nil
		},
	}

	mockRunner := &mockProcessRunner{}
	service := New(mockDB, mockRunner)
	result, err := service.DisableProcess(context.Background(), "test-function")

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Fatal("Expected non-nil result")
	}
	if !result.Success {
		t.Error("Expected Success to be true")
	}
}

func TestUnitValidateProcessExists_WithEnabledFlag(t *testing.T) {
	metadata := &database.FunctionMetadata{ID: 123}
	enabled := false

	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return metadata, nil
		},
		getProcessPIDFunc: func(ctx context.Context, functionID int) (*int, error) {
			return nil, nil // No PID
		},
		getProcessEnabledFunc: func(ctx context.Context, functionID int) (*bool, error) {
			return &enabled, nil // Has enabled flag, so it's a process
		},
		getFunctionEnvVarsFunc: func(ctx context.Context, id int) (map[string]string, error) {
			return map[string]string{"META_TYPE": "process"}, nil
		},
		setProcessEnabledFunc: func(ctx context.Context, functionID int, enabled bool) error {
			return nil
		},
	}

	mockRunner := &mockProcessRunner{}
	service := New(mockDB, mockRunner)
	result, err := service.EnableProcess(context.Background(), "test-function")

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Fatal("Expected non-nil result")
	}
	if !result.Success {
		t.Error("Expected Success to be true")
	}
}


