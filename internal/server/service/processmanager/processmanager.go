package processmanager

import (
	"context"
	"fmt"

	"trezo-funk/internal/database"
)

// ProcessRunner interface for starting and stopping processes
type ProcessRunner interface {
	StartProcess(ctx context.Context, functionID int, functionName string, binaryData []byte, envVars map[string]string) error
	StopProcess(ctx context.Context, functionID int, pid int) error
}

// ProcessManagementServiceInterface defines the interface for process management operations.
// This interface is used by HTTP handlers to enable unit testing with mocks.
type ProcessManagementServiceInterface interface {
	DisableProcess(ctx context.Context, functionName string) (*ProcessResult, error)
	EnableProcess(ctx context.Context, functionName string) (*ProcessResult, error)
	StartProcess(ctx context.Context, functionName string) (*StartProcessResult, error)
	StopProcess(ctx context.Context, functionName string) (*StopProcessResult, error)
	GetProcessOverview(ctx context.Context) ([]database.FunctionOverview, error)
}

// ProcessManagementService handles process lifecycle management.
type ProcessManagementService struct {
	db            database.ProcessManager
	processRunner ProcessRunner
}

// New creates a new ProcessManagementService instance.
func New(db database.ProcessManager, processRunner ProcessRunner) *ProcessManagementService {
	return &ProcessManagementService{
		db:            db,
		processRunner: processRunner,
	}
}

// ProcessResult represents the result of a process management operation.
type ProcessResult struct {
	FunctionName string
	Success      bool
	Message      string
}

// StartProcessResult represents the result of starting a process.
type StartProcessResult struct {
	FunctionName string
	Started      bool
	Message      string
}

// StopProcessResult represents the result of stopping a process.
type StopProcessResult struct {
	FunctionName string
	Stopped      bool
	Message      string
}

// ProcessManagementError represents process management errors.
type ProcessManagementError struct {
	Type    string
	Message string
	Err     error
}

func (e *ProcessManagementError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Type, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Type, e.Message)
}

// GetProcessOverview returns an overview of all functions and their process status.
func (s *ProcessManagementService) GetProcessOverview(ctx context.Context) ([]database.FunctionOverview, error) {
	functions, err := s.db.GetAllFunctions(ctx)
	if err != nil {
		return nil, &ProcessManagementError{
			Type:    "Database",
			Message: "failed to get functions overview",
			Err:     err,
		}
	}

	return functions, nil
}
