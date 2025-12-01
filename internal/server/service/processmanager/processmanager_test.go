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

// mockProcessManager is a mock implementation of database.ProcessManager for testing.
type mockProcessManager struct {
	getFunctionMetadataFunc func(ctx context.Context, name string) (*database.FunctionMetadata, error)
	getProcessPIDFunc       func(ctx context.Context, functionID int) (*int, error)
	getProcessEnabledFunc   func(ctx context.Context, functionID int) (*bool, error)
	getFunctionBinaryFunc   func(ctx context.Context, id int) ([]byte, error)
	getFunctionEnvVarsFunc  func(ctx context.Context, id int) (map[string]string, error)
	setProcessEnabledFunc   func(ctx context.Context, functionID int, enabled bool) error
	resetRestartCountFunc   func(ctx context.Context, functionID int) error
	clearProcessPIDFunc     func(ctx context.Context, functionID int) error
	getAllFunctionsFunc     func(ctx context.Context) ([]database.FunctionOverview, error)
}

func (m *mockProcessManager) GetFunctionMetadata(ctx context.Context, name string) (*database.FunctionMetadata, error) {
	if m.getFunctionMetadataFunc != nil {
		return m.getFunctionMetadataFunc(ctx, name)
	}
	return nil, errors.New("mock not configured")
}

func (m *mockProcessManager) GetProcessPID(ctx context.Context, functionID int) (*int, error) {
	if m.getProcessPIDFunc != nil {
		return m.getProcessPIDFunc(ctx, functionID)
	}
	return nil, errors.New("mock not configured")
}

func (m *mockProcessManager) GetProcessEnabled(ctx context.Context, functionID int) (*bool, error) {
	if m.getProcessEnabledFunc != nil {
		return m.getProcessEnabledFunc(ctx, functionID)
	}
	return nil, errors.New("mock not configured")
}

func (m *mockProcessManager) GetFunctionBinary(ctx context.Context, id int) ([]byte, error) {
	if m.getFunctionBinaryFunc != nil {
		return m.getFunctionBinaryFunc(ctx, id)
	}
	return nil, errors.New("mock not configured")
}

func (m *mockProcessManager) GetFunctionEnvVars(ctx context.Context, id int) (map[string]string, error) {
	if m.getFunctionEnvVarsFunc != nil {
		return m.getFunctionEnvVarsFunc(ctx, id)
	}
	return nil, errors.New("mock not configured")
}

func (m *mockProcessManager) SetProcessEnabled(ctx context.Context, functionID int, enabled bool) error {
	if m.setProcessEnabledFunc != nil {
		return m.setProcessEnabledFunc(ctx, functionID, enabled)
	}
	return errors.New("mock not configured")
}

func (m *mockProcessManager) ResetRestartCount(ctx context.Context, functionID int) error {
	if m.resetRestartCountFunc != nil {
		return m.resetRestartCountFunc(ctx, functionID)
	}
	return errors.New("mock not configured")
}

func (m *mockProcessManager) ClearProcessPID(ctx context.Context, functionID int) error {
	if m.clearProcessPIDFunc != nil {
		return m.clearProcessPIDFunc(ctx, functionID)
	}
	return errors.New("mock not configured")
}

func (m *mockProcessManager) GetAllFunctions(ctx context.Context) ([]database.FunctionOverview, error) {
	if m.getAllFunctionsFunc != nil {
		return m.getAllFunctionsFunc(ctx)
	}
	return nil, errors.New("mock not configured")
}

// Additional methods required by database.ProcessManager interface
func (m *mockProcessManager) UpdateProcessPID(ctx context.Context, functionID int, pid *int) error {
	return errors.New("not implemented in mock")
}

func (m *mockProcessManager) IncrementRestartCount(ctx context.Context, functionID int) error {
	return errors.New("not implemented in mock")
}

func (m *mockProcessManager) GetAllProcessFunctions(ctx context.Context) ([]database.ProcessFunction, error) {
	return nil, errors.New("not implemented in mock")
}

// mockProcessRunner is a mock implementation of ProcessRunner for testing.
type mockProcessRunner struct {
	startProcessFunc func(ctx context.Context, functionID int, functionName string, binaryData []byte, envVars map[string]string) error
	stopProcessFunc  func(ctx context.Context, functionID int, pid int) error
}

func (m *mockProcessRunner) StartProcess(ctx context.Context, functionID int, functionName string, binaryData []byte, envVars map[string]string) error {
	if m.startProcessFunc != nil {
		return m.startProcessFunc(ctx, functionID, functionName, binaryData, envVars)
	}
	return errors.New("mock not configured")
}

func (m *mockProcessRunner) StopProcess(ctx context.Context, functionID int, pid int) error {
	if m.stopProcessFunc != nil {
		return m.stopProcessFunc(ctx, functionID, pid)
	}
	return errors.New("mock not configured")
}

func TestStartProcess_Success(t *testing.T) {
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
			if envVars["PROCESS"] != "true" {
				t.Error("Expected PROCESS=true in env vars")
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

func TestStartProcess_FunctionNotFound(t *testing.T) {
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

func TestStartProcess_AlreadyRunning(t *testing.T) {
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

func TestStartProcess_Disabled(t *testing.T) {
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

func TestStopProcess_Success(t *testing.T) {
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

func TestStopProcess_NotRunning(t *testing.T) {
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

func TestDisableProcess_Success(t *testing.T) {
	metadata := &database.FunctionMetadata{ID: 123}
	pid := 4567

	mockDB := &mockProcessManager{
		getFunctionMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
			return metadata, nil
		},
		getProcessPIDFunc: func(ctx context.Context, functionID int) (*int, error) {
			return &pid, nil // Has PID, so it's a process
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

func TestEnableProcess_Success(t *testing.T) {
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

func TestGetProcessOverview_Success(t *testing.T) {
	overview := []database.FunctionOverview{
		{Name: "func1"},
		{Name: "func2"},
	}

	mockDB := &mockProcessManager{
		getAllFunctionsFunc: func(ctx context.Context) ([]database.FunctionOverview, error) {
			return overview, nil
		},
	}

	mockRunner := &mockProcessRunner{}
	service := New(mockDB, mockRunner)
	result, err := service.GetProcessOverview(context.Background())

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(result) != 2 {
		t.Errorf("Expected 2 functions, got %d", len(result))
	}
}

func TestPrepareEnvironmentVariables_NilMap(t *testing.T) {
	result := prepareEnvironmentVariables(nil)
	if result == nil {
		t.Fatal("Expected non-nil map")
	}
	if result["PROCESS"] != "true" {
		t.Error("Expected PROCESS=true")
	}
}

func TestPrepareEnvironmentVariables_ExistingMap(t *testing.T) {
	envVars := map[string]string{"KEY": "value"}
	result := prepareEnvironmentVariables(envVars)
	if result["PROCESS"] != "true" {
		t.Error("Expected PROCESS=true")
	}
	if result["KEY"] != "value" {
		t.Error("Expected existing key to be preserved")
	}
}
