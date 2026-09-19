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

func (m *mockProcessManager) ListUserFilePaths(ctx context.Context) ([]string, error) {
	return nil, nil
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

func TestUnitGetProcessOverview_Success(t *testing.T) {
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

func TestUnitGetProcessOverview_DatabaseError(t *testing.T) {
	mockDB := &mockProcessManager{
		getAllFunctionsFunc: func(ctx context.Context) ([]database.FunctionOverview, error) {
			return nil, errors.New("database connection failed")
		},
	}

	mockRunner := &mockProcessRunner{}
	service := New(mockDB, mockRunner)
	result, err := service.GetProcessOverview(context.Background())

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
