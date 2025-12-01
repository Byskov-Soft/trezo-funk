package processmanager

import (
	"context"
	"fmt"
	"log"
)

// StopProcess stops a running process for a function.
func (s *ProcessManagementService) StopProcess(ctx context.Context, functionName string) (*StopProcessResult, error) {
	// Get function metadata
	metadata, err := s.getFunctionMetadata(ctx, functionName)
	if err != nil {
		return nil, &ProcessManagementError{
			Type:    "NotFound",
			Message: fmt.Sprintf("function not found: %s", functionName),
			Err:     err,
		}
	}

	// Get PID
	pid, err := s.db.GetProcessPID(ctx, metadata.ID)
	if err != nil {
		return nil, &ProcessManagementError{
			Type:    "Database",
			Message: "failed to get process PID",
			Err:     err,
		}
	}

	// Check if process is running
	if pid == nil {
		return nil, &ProcessManagementError{
			Type:    "InvalidOperation",
			Message: fmt.Sprintf("process for function '%s' is not running", functionName),
		}
	}

	// Stop the process
	log.Printf("Stopping process for function '%s' (ID: %d, PID: %d)", functionName, metadata.ID, *pid)
	if err := s.processRunner.StopProcess(ctx, metadata.ID, *pid); err != nil {
		return nil, &ProcessManagementError{
			Type:    "Process",
			Message: fmt.Sprintf("failed to stop process: %v", err),
			Err:     err,
		}
	}

	// Clear PID and reset restart_count (StopProcess already does this, but ensure it)
	if err := s.db.ClearProcessPID(ctx, metadata.ID); err != nil {
		log.Printf("Warning: Failed to clear PID after stopping process: %v", err)
	}

	return &StopProcessResult{
		FunctionName: functionName,
		Stopped:      true,
		Message:      "process stopped successfully",
	}, nil
}
