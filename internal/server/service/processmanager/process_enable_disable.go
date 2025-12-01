package processmanager

import (
	"context"
	"fmt"
	"log"
)

// DisableProcess disables a process so the scheduler ignores it.
func (s *ProcessManagementService) DisableProcess(ctx context.Context, functionName string) (*ProcessResult, error) {
	// Get function metadata
	metadata, err := s.getFunctionMetadata(ctx, functionName)
	if err != nil {
		return nil, &ProcessManagementError{
			Type:    "NotFound",
			Message: fmt.Sprintf("function not found: %s", functionName),
			Err:     err,
		}
	}

	// Validate function is a process
	if err := s.validateProcessExists(ctx, functionName, metadata); err != nil {
		return nil, err
	}

	// Set enabled to false
	if err := s.db.SetProcessEnabled(ctx, metadata.ID, false); err != nil {
		return nil, &ProcessManagementError{
			Type:    "Database",
			Message: "failed to disable process",
			Err:     err,
		}
	}

	log.Printf("Disabled process for function '%s' (ID: %d)", functionName, metadata.ID)

	return &ProcessResult{
		FunctionName: functionName,
		Success:      true,
		Message:      "process disabled successfully",
	}, nil
}

// EnableProcess enables a disabled process.
func (s *ProcessManagementService) EnableProcess(ctx context.Context, functionName string) (*ProcessResult, error) {
	// Get function metadata
	metadata, err := s.getFunctionMetadata(ctx, functionName)
	if err != nil {
		return nil, &ProcessManagementError{
			Type:    "NotFound",
			Message: fmt.Sprintf("function not found: %s", functionName),
			Err:     err,
		}
	}

	// Validate function is a process
	if err := s.validateProcessExists(ctx, functionName, metadata); err != nil {
		return nil, err
	}

	// Set enabled to true
	if err := s.db.SetProcessEnabled(ctx, metadata.ID, true); err != nil {
		return nil, &ProcessManagementError{
			Type:    "Database",
			Message: "failed to enable process",
			Err:     err,
		}
	}

	log.Printf("Enabled process for function '%s' (ID: %d)", functionName, metadata.ID)

	return &ProcessResult{
		FunctionName: functionName,
		Success:      true,
		Message:      "process enabled successfully",
	}, nil
}
