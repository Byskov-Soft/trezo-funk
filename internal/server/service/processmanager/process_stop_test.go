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

func TestUnitStopProcess_Success(t *testing.T) {
	metadata := &database.FunctionMetadata{ID: 123}
	pid := 4567

	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return metadata, nil
		},
		getProcessPIDFunc: func(ctx context.Context, functionID int) (*int, error) {
			return &pid, nil
		},
		clearProcessPIDFunc: func(ctx context.Context, functionID int) error {
			return nil
		},
	}

	stopCalled := false
	mockRunner := &mockProcessRunner{
		stopProcessFunc: func(ctx context.Context, functionID int, pid int) error {
			stopCalled = true
			if functionID != 123 {
				t.Errorf("Expected functionID 123, got %d", functionID)
			}
			if pid != 4567 {
				t.Errorf("Expected pid 4567, got %d", pid)
			}
			return nil
		},
	}

	service := New(mockDB, mockRunner)
	result, err := service.StopProcess(context.Background(), "test-function")

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Fatal("Expected non-nil result")
	}
	if !result.Stopped {
		t.Error("Expected Stopped to be true")
	}
	if !stopCalled {
		t.Error("Expected StopProcess to be called")
	}
}

func TestUnitStopProcess_NotRunning(t *testing.T) {
	metadata := &database.FunctionMetadata{ID: 123}

	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return metadata, nil
		},
		getProcessPIDFunc: func(ctx context.Context, functionID int) (*int, error) {
			return nil, nil // Not running
		},
	}

	mockRunner := &mockProcessRunner{}
	service := New(mockDB, mockRunner)
	result, err := service.StopProcess(context.Background(), "test-function")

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

func TestUnitStopProcess_FunctionNotFound(t *testing.T) {
	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return nil, errors.New("function not found")
		},
	}

	mockRunner := &mockProcessRunner{}
	service := New(mockDB, mockRunner)
	result, err := service.StopProcess(context.Background(), "nonexistent")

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

func TestUnitStopProcess_GetPIDError(t *testing.T) {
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
	result, err := service.StopProcess(context.Background(), "test-function")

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

func TestUnitStopProcess_RunnerError(t *testing.T) {
	metadata := &database.FunctionMetadata{ID: 123}
	pid := 4567

	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return metadata, nil
		},
		getProcessPIDFunc: func(ctx context.Context, functionID int) (*int, error) {
			return &pid, nil
		},
		clearProcessPIDFunc: func(ctx context.Context, functionID int) error {
			return nil
		},
	}

	mockRunner := &mockProcessRunner{
		stopProcessFunc: func(ctx context.Context, functionID int, pid int) error {
			return errors.New("failed to stop process")
		},
	}

	service := New(mockDB, mockRunner)
	result, err := service.StopProcess(context.Background(), "test-function")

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

func TestUnitStopProcess_ClearPIDError(t *testing.T) {
	metadata := &database.FunctionMetadata{ID: 123}
	pid := 4567

	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return metadata, nil
		},
		getProcessPIDFunc: func(ctx context.Context, functionID int) (*int, error) {
			return &pid, nil
		},
		clearProcessPIDFunc: func(ctx context.Context, functionID int) error {
			return errors.New("database connection failed")
		},
	}

	mockRunner := &mockProcessRunner{
		stopProcessFunc: func(ctx context.Context, functionID int, pid int) error {
			return nil
		},
	}

	service := New(mockDB, mockRunner)
	// ClearPID error is logged but doesn't fail the operation
	result, err := service.StopProcess(context.Background(), "test-function")

	if err != nil {
		t.Fatalf("Expected no error (ClearPID error is logged but doesn't fail), got %v", err)
	}
	if result == nil {
		t.Fatal("Expected non-nil result")
	}
	if !result.Stopped {
		t.Error("Expected Stopped to be true")
	}
}


