// Mocking strategy:
// - Database: Mocked (using mockProcessManager interface)
// - ProcessRunner: Mocked (using mockProcessRunner interface)
// - Process execution: Not tested (ProcessRunner is mocked)

package scheduler

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
	"time"

	"trezo-funk/internal/config"
	"trezo-funk/internal/database"
)

// mockProcessManager is a mock implementation of ProcessManager for testing.
type mockProcessManager struct {
	getAllProcessFunctionsFunc func(ctx context.Context) ([]database.ProcessFunction, error)
	incrementRestartCountFunc  func(ctx context.Context, functionID int) error
	setProcessEnabledFunc      func(ctx context.Context, functionID int, enabled bool) error
	clearProcessPIDFunc        func(ctx context.Context, functionID int) error
	listUserFilePathsFunc      func(ctx context.Context) ([]string, error)
}

func (m *mockProcessManager) GetAllProcessFunctions(ctx context.Context) ([]database.ProcessFunction, error) {
	if m.getAllProcessFunctionsFunc != nil {
		return m.getAllProcessFunctionsFunc(ctx)
	}
	return nil, nil
}

func (m *mockProcessManager) IncrementRestartCount(ctx context.Context, functionID int) error {
	if m.incrementRestartCountFunc != nil {
		return m.incrementRestartCountFunc(ctx, functionID)
	}
	return nil
}

func (m *mockProcessManager) SetProcessEnabled(ctx context.Context, functionID int, enabled bool) error {
	if m.setProcessEnabledFunc != nil {
		return m.setProcessEnabledFunc(ctx, functionID, enabled)
	}
	return nil
}

func (m *mockProcessManager) ClearProcessPID(ctx context.Context, functionID int) error {
	if m.clearProcessPIDFunc != nil {
		return m.clearProcessPIDFunc(ctx, functionID)
	}
	return nil
}

// Implement other required methods (not used in these tests but required by interface)
func (m *mockProcessManager) UpdateProcessPID(ctx context.Context, functionID int, pid *int) error {
	return nil
}

func (m *mockProcessManager) GetProcessPID(ctx context.Context, functionID int) (*int, error) {
	return nil, nil
}

func (m *mockProcessManager) ResetRestartCount(ctx context.Context, functionID int) error {
	return nil
}

func (m *mockProcessManager) GetFunctionBinary(ctx context.Context, id int) ([]byte, error) {
	return nil, nil
}

func (m *mockProcessManager) GetFunctionEnvVars(ctx context.Context, id int) (map[string]string, error) {
	return nil, nil
}

func (m *mockProcessManager) GetProcessEnabled(ctx context.Context, functionID int) (*bool, error) {
	return nil, nil
}

func (m *mockProcessManager) GetAllFunctions(ctx context.Context) ([]database.FunctionOverview, error) {
	return nil, nil
}

func (m *mockProcessManager) GetFunctionMetadata(ctx context.Context, name string) (*database.FunctionMetadata, error) {
	return nil, nil
}

func (m *mockProcessManager) ListUserFilePaths(ctx context.Context) ([]string, error) {
	if m.listUserFilePathsFunc != nil {
		return m.listUserFilePathsFunc(ctx)
	}
	return nil, nil
}

// mockProcessRunner is a mock implementation of ProcessRunner for testing.
type mockProcessRunner struct {
	startProcessFunc func(ctx context.Context, functionID int, functionName string, binaryData []byte, envVars map[string]string) error
}

func (m *mockProcessRunner) StartProcess(ctx context.Context, functionID int, functionName string, binaryData []byte, envVars map[string]string) error {
	if m.startProcessFunc != nil {
		return m.startProcessFunc(ctx, functionID, functionName, binaryData, envVars)
	}
	return nil
}

func TestUnitStart_Success(t *testing.T) {
	mockDB := &mockProcessManager{}
	mockRunner := &mockProcessRunner{}
	cfg := &config.Config{
		Server: config.ServerConfig{
			MaxProcessTry: 10,
		},
	}

	scheduler := New(mockDB, mockRunner, cfg)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	err := scheduler.Start(ctx)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Give it a moment to start
	time.Sleep(100 * time.Millisecond)

	// Verify it's started
	scheduler.mu.Lock()
	started := scheduler.started
	scheduler.mu.Unlock()

	if !started {
		t.Error("Expected scheduler to be started")
	}
}

func TestUnitStart_AlreadyStarted(t *testing.T) {
	mockDB := &mockProcessManager{}
	mockRunner := &mockProcessRunner{}
	cfg := &config.Config{}

	scheduler := New(mockDB, mockRunner, cfg)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start first time
	err := scheduler.Start(ctx)
	if err != nil {
		t.Fatalf("Expected no error on first start, got %v", err)
	}

	// Try to start again
	err = scheduler.Start(ctx)
	if err == nil {
		t.Fatal("Expected error for already started scheduler")
	}

	if err.Error() != "scheduler already started" {
		t.Errorf("Expected 'scheduler already started' error, got: %v", err)
	}
}

func TestUnitRun_ContextCancellation(t *testing.T) {
	mockDB := &mockProcessManager{
		getAllProcessFunctionsFunc: func(ctx context.Context) ([]database.ProcessFunction, error) {
			return []database.ProcessFunction{}, nil
		},
	}
	mockRunner := &mockProcessRunner{}
	cfg := &config.Config{}

	scheduler := New(mockDB, mockRunner, cfg)

	ctx, cancel := context.WithCancel(context.Background())

	// Start scheduler
	err := scheduler.Start(ctx)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Wait a bit to ensure it's running
	time.Sleep(100 * time.Millisecond)

	// Cancel context
	cancel()

	// Wait for scheduler to stop
	time.Sleep(200 * time.Millisecond)

	// Verify it stopped (we can't directly check, but if it didn't stop,
	// the test would hang or we'd see errors)
}

func TestUnitRun_PeriodicChecks(t *testing.T) {
	checkCount := 0
	var mu sync.Mutex

	mockDB := &mockProcessManager{
		getAllProcessFunctionsFunc: func(ctx context.Context) ([]database.ProcessFunction, error) {
			mu.Lock()
			checkCount++
			mu.Unlock()
			return []database.ProcessFunction{}, nil
		},
	}
	mockRunner := &mockProcessRunner{}
	cfg := &config.Config{}

	scheduler := New(mockDB, mockRunner, cfg)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start scheduler
	err := scheduler.Start(ctx)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Wait for at least one periodic check (30 seconds + initial check)
	// For testing, we'll wait a shorter time and verify initial check happened
	time.Sleep(200 * time.Millisecond)

	mu.Lock()
	count := checkCount
	mu.Unlock()

	// Should have at least the initial check
	if count < 1 {
		t.Error("Expected at least one check to be performed")
	}

	// Cancel to stop
	cancel()
	time.Sleep(100 * time.Millisecond)
}

func TestUnitCheckProcesses_NoProcesses(t *testing.T) {
	mockDB := &mockProcessManager{
		getAllProcessFunctionsFunc: func(ctx context.Context) ([]database.ProcessFunction, error) {
			return []database.ProcessFunction{}, nil
		},
	}
	mockRunner := &mockProcessRunner{}
	cfg := &config.Config{}

	scheduler := New(mockDB, mockRunner, cfg)

	ctx := context.Background()
	scheduler.checkProcesses(ctx)

	// Should complete without errors
}

func TestUnitCheckProcesses_StoppedProcess(t *testing.T) {
	startCalled := false
	var startFunctionID int
	var startFunctionName string

	mockDB := &mockProcessManager{
		getAllProcessFunctionsFunc: func(ctx context.Context) ([]database.ProcessFunction, error) {
			return []database.ProcessFunction{
				{
					ID:           1,
					Name:         "test-function",
					PID:          nil, // Stopped
					RestartCount: 0,
					Binary:       []byte("binary data"),
					EnvVars:      map[string]string{"KEY": "value"},
					Enabled:      boolPtr(true),
				},
			}, nil
		},
		incrementRestartCountFunc: func(ctx context.Context, functionID int) error {
			return nil
		},
	}
	mockRunner := &mockProcessRunner{
		startProcessFunc: func(ctx context.Context, functionID int, functionName string, binaryData []byte, envVars map[string]string) error {
			startCalled = true
			startFunctionID = functionID
			startFunctionName = functionName
			return nil
		},
	}
	cfg := &config.Config{
		Server: config.ServerConfig{
			MaxProcessTry: 10,
		},
	}

	scheduler := New(mockDB, mockRunner, cfg)

	ctx := context.Background()
	scheduler.checkProcesses(ctx)

	if !startCalled {
		t.Error("Expected StartProcess to be called for stopped process")
	}

	if startFunctionID != 1 {
		t.Errorf("Expected functionID 1, got %d", startFunctionID)
	}

	if startFunctionName != "test-function" {
		t.Errorf("Expected functionName 'test-function', got '%s'", startFunctionName)
	}
}

func TestUnitCheckProcesses_RunningProcess(t *testing.T) {
	// Use current process PID to simulate a running process
	currentPID := syscall.Getpid()

	mockDB := &mockProcessManager{
		getAllProcessFunctionsFunc: func(ctx context.Context) ([]database.ProcessFunction, error) {
			return []database.ProcessFunction{
				{
					ID:           1,
					Name:         "test-function",
					PID:          intPtr(currentPID), // Running
					RestartCount: 0,
					Binary:       []byte("binary data"),
					EnvVars:      map[string]string{"KEY": "value"},
					Enabled:      boolPtr(true),
				},
			}, nil
		},
	}
	mockRunner := &mockProcessRunner{}

	cfg := &config.Config{
		Server: config.ServerConfig{
			MaxProcessTry: 10,
		},
	}

	scheduler := New(mockDB, mockRunner, cfg)

	ctx := context.Background()
	scheduler.checkProcesses(ctx)

	// Should not call StartProcess since process is running
	// (we can't easily verify this without more complex mocking, but the test verifies no panic)
}

func TestUnitCheckProcesses_DeadProcess(t *testing.T) {
	// Use a non-existent PID
	nonExistentPID := 999999

	restartCalled := false
	startCalled := false

	mockDB := &mockProcessManager{
		getAllProcessFunctionsFunc: func(ctx context.Context) ([]database.ProcessFunction, error) {
			return []database.ProcessFunction{
				{
					ID:           1,
					Name:         "test-function",
					PID:          intPtr(nonExistentPID), // Dead process
					RestartCount: 0,
					Binary:       []byte("binary data"),
					EnvVars:      map[string]string{"KEY": "value"},
					Enabled:      boolPtr(true),
				},
			}, nil
		},
		incrementRestartCountFunc: func(ctx context.Context, functionID int) error {
			restartCalled = true
			return nil
		},
		clearProcessPIDFunc: func(ctx context.Context, functionID int) error {
			return nil
		},
	}
	mockRunner := &mockProcessRunner{
		startProcessFunc: func(ctx context.Context, functionID int, functionName string, binaryData []byte, envVars map[string]string) error {
			startCalled = true
			return nil
		},
	}

	cfg := &config.Config{
		Server: config.ServerConfig{
			MaxProcessTry: 10,
		},
	}

	scheduler := New(mockDB, mockRunner, cfg)

	ctx := context.Background()
	scheduler.checkProcesses(ctx)

	if !restartCalled {
		t.Error("Expected IncrementRestartCount to be called for dead process")
	}

	if !startCalled {
		t.Error("Expected StartProcess to be called to restart dead process")
	}
}

func TestUnitCheckProcesses_RestartCountExceeded(t *testing.T) {
	disableCalled := false
	var disabledFunctionID int

	mockDB := &mockProcessManager{
		getAllProcessFunctionsFunc: func(ctx context.Context) ([]database.ProcessFunction, error) {
			return []database.ProcessFunction{
				{
					ID:           1,
					Name:         "test-function",
					PID:          nil, // Stopped
					RestartCount: 10,  // At limit
					Binary:       []byte("binary data"),
					EnvVars:      map[string]string{"KEY": "value"},
					Enabled:      boolPtr(true),
				},
			}, nil
		},
		setProcessEnabledFunc: func(ctx context.Context, functionID int, enabled bool) error {
			if !enabled {
				disableCalled = true
				disabledFunctionID = functionID
			}
			return nil
		},
	}
	mockRunner := &mockProcessRunner{}

	cfg := &config.Config{
		Server: config.ServerConfig{
			MaxProcessTry: 10,
		},
	}

	scheduler := New(mockDB, mockRunner, cfg)

	ctx := context.Background()
	scheduler.checkProcesses(ctx)

	if !disableCalled {
		t.Error("Expected SetProcessEnabled(false) to be called when restart count exceeded")
	}

	if disabledFunctionID != 1 {
		t.Errorf("Expected functionID 1 to be disabled, got %d", disabledFunctionID)
	}
}

func TestUnitCheckProcesses_DatabaseError(t *testing.T) {
	mockDB := &mockProcessManager{
		getAllProcessFunctionsFunc: func(ctx context.Context) ([]database.ProcessFunction, error) {
			return nil, errors.New("database connection failed")
		},
	}
	mockRunner := &mockProcessRunner{}
	cfg := &config.Config{}

	scheduler := New(mockDB, mockRunner, cfg)

	ctx := context.Background()
	// Should not panic on database error
	scheduler.checkProcesses(ctx)
}

func TestUnitCheckProcesses_StartProcessError(t *testing.T) {
	mockDB := &mockProcessManager{
		getAllProcessFunctionsFunc: func(ctx context.Context) ([]database.ProcessFunction, error) {
			return []database.ProcessFunction{
				{
					ID:           1,
					Name:         "test-function",
					PID:          nil, // Stopped
					RestartCount: 0,
					Binary:       []byte("binary data"),
					EnvVars:      map[string]string{"KEY": "value"},
					Enabled:      boolPtr(true),
				},
			}, nil
		},
		incrementRestartCountFunc: func(ctx context.Context, functionID int) error {
			return nil
		},
	}
	mockRunner := &mockProcessRunner{
		startProcessFunc: func(ctx context.Context, functionID int, functionName string, binaryData []byte, envVars map[string]string) error {
			return errors.New("failed to start process")
		},
	}

	cfg := &config.Config{
		Server: config.ServerConfig{
			MaxProcessTry: 10,
		},
	}

	scheduler := New(mockDB, mockRunner, cfg)

	ctx := context.Background()
	// Should not panic on StartProcess error
	scheduler.checkProcesses(ctx)
}

func TestUnitIsProcessRunning_RunningProcess(t *testing.T) {
	// Use current process PID
	currentPID := syscall.Getpid()

	mockDB := &mockProcessManager{}
	mockRunner := &mockProcessRunner{}
	cfg := &config.Config{}

	scheduler := New(mockDB, mockRunner, cfg)

	running := scheduler.isProcessRunning(currentPID)
	if !running {
		t.Error("Expected current process to be running")
	}
}

func TestUnitIsProcessRunning_NonExistentProcess(t *testing.T) {
	// Use a very high PID that's unlikely to exist
	nonExistentPID := 999999

	mockDB := &mockProcessManager{}
	mockRunner := &mockProcessRunner{}
	cfg := &config.Config{}

	scheduler := New(mockDB, mockRunner, cfg)

	running := scheduler.isProcessRunning(nonExistentPID)
	if running {
		t.Error("Expected non-existent process to not be running")
	}
}

func TestUnitIsProcessRunning_PermissionError(t *testing.T) {
	// This is harder to test without actually having a process we can't access
	// For now, we'll test with a non-existent PID which should return false
	nonExistentPID := 999999

	mockDB := &mockProcessManager{}
	mockRunner := &mockProcessRunner{}
	cfg := &config.Config{}

	scheduler := New(mockDB, mockRunner, cfg)

	running := scheduler.isProcessRunning(nonExistentPID)
	if running {
		t.Error("Expected non-existent process to not be running")
	}
}

// Helper functions

func boolPtr(b bool) *bool {
	return &b
}

func intPtr(i int) *int {
	return &i
}

func TestUnitCleanupOldFiles_RemovesFilesOlderThanMaxAge(t *testing.T) {
	dir := t.TempDir()
	oldPath := filepath.Join(dir, "old.txt")
	if err := os.WriteFile(oldPath, []byte("old"), 0644); err != nil {
		t.Fatalf("failed to write old file: %v", err)
	}
	oldTime := time.Now().Add(-6 * time.Minute)
	if err := os.Chtimes(oldPath, oldTime, oldTime); err != nil {
		t.Fatalf("failed to set old mtime: %v", err)
	}

	cfg := &config.Config{
		Server: config.ServerConfig{
			MaxProcessTry: 10,
			FilesDir:      dir,
		},
	}
	scheduler := New(&mockProcessManager{}, &mockProcessRunner{}, cfg)
	scheduler.cleanupOldFiles(context.Background())

	if _, err := os.Stat(oldPath); !os.IsNotExist(err) {
		t.Error("expected file older than 5 minutes to be deleted")
	}
}

func TestUnitCleanupOldFiles_IgnoresFilesNewerThanMaxAge(t *testing.T) {
	dir := t.TempDir()
	newPath := filepath.Join(dir, "new.txt")
	if err := os.WriteFile(newPath, []byte("new"), 0644); err != nil {
		t.Fatalf("failed to write new file: %v", err)
	}

	cfg := &config.Config{
		Server: config.ServerConfig{
			MaxProcessTry: 10,
			FilesDir:      dir,
		},
	}
	scheduler := New(&mockProcessManager{}, &mockProcessRunner{}, cfg)
	scheduler.cleanupOldFiles(context.Background())

	if _, err := os.Stat(newPath); err != nil {
		t.Errorf("expected recent file to be retained: %v", err)
	}
}

func TestUnitCleanupOldFiles_HandlesNonExistentDirectory(t *testing.T) {
	mockPM := &mockProcessManager{}
	mockPR := &mockProcessRunner{}
	cfg := &config.Config{
		Server: config.ServerConfig{
			MaxProcessTry: 10,
			FilesDir:      filepath.Join(t.TempDir(), "missing"),
		},
	}

	scheduler := New(mockPM, mockPR, cfg)
	ctx := context.Background()
	scheduler.cleanupOldFiles(ctx)
}

func TestUnitCleanupOldFiles_HandlesDirectoryReadError(t *testing.T) {
	notDir := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(notDir, []byte("x"), 0644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}

	cfg := &config.Config{
		Server: config.ServerConfig{
			MaxProcessTry: 10,
			FilesDir:      notDir,
		},
	}
	scheduler := New(&mockProcessManager{}, &mockProcessRunner{}, cfg)
	scheduler.cleanupOldFiles(context.Background())
}

func TestUnitCleanupOldFiles_SkipsRegisteredUserFiles(t *testing.T) {
	dir := t.TempDir()
	oldPath := filepath.Join(dir, "kept.txt")
	if err := os.WriteFile(oldPath, []byte("keep"), 0644); err != nil {
		t.Fatalf("failed to write old file: %v", err)
	}
	oldTime := time.Now().Add(-6 * time.Minute)
	if err := os.Chtimes(oldPath, oldTime, oldTime); err != nil {
		t.Fatalf("failed to set old mtime: %v", err)
	}

	cfg := &config.Config{
		Server: config.ServerConfig{
			MaxProcessTry: 10,
			FilesDir:      dir,
		},
	}
	scheduler := New(&mockProcessManager{
		listUserFilePathsFunc: func(ctx context.Context) ([]string, error) {
			return []string{oldPath}, nil
		},
	}, &mockProcessRunner{}, cfg)
	scheduler.cleanupOldFiles(context.Background())

	if _, err := os.Stat(oldPath); err != nil {
		t.Errorf("expected registered file to be retained: %v", err)
	}
}
