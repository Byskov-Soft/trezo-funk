package processmanager

import (
	"context"
	"fmt"
	"log"
)

// StartProcess manually starts a process for a function.
// It bypasses MAX_PROCESS_TRY limit and resets restart_count to 0.
func (s *ProcessManagementService) StartProcess(ctx context.Context, functionName string) (*StartProcessResult, error) {
	// Get function metadata to check if it exists
	metadata, err := s.getFunctionMetadata(ctx, functionName)
	if err != nil {
		return nil, &ProcessManagementError{
			Type:    "NotFound",
			Message: fmt.Sprintf("function not found: %s", functionName),
			Err:     err,
		}
	}

	// Validate process can be started
	if err := s.validateProcessCanStart(ctx, functionName, metadata); err != nil {
		return nil, err
	}

	// Get binary and environment variables
	resources, err := s.getProcessResources(ctx, metadata.ID)
	if err != nil {
		return nil, err
	}

	// Prepare environment variables (metadata variables are already in env vars)
	envVars := prepareEnvironmentVariables(resources.envVars)

	// Ensure enabled is set to true for manual start
	if err := s.ensureProcessEnabled(ctx, metadata.ID); err != nil {
		return nil, err
	}

	// Reset restart_count to 0 for manual start
	if err := s.db.ResetRestartCount(ctx, metadata.ID); err != nil {
		return nil, &ProcessManagementError{
			Type:    "Database",
			Message: "failed to reset restart count",
			Err:     err,
		}
	}

	// Start the process (manual start bypasses MAX_PROCESS_TRY)
	log.Printf("Manually starting process for function '%s' (ID: %d)", functionName, metadata.ID)
	if err := s.processRunner.StartProcess(ctx, metadata.ID, functionName, resources.binary, envVars); err != nil {
		return nil, &ProcessManagementError{
			Type:    "Process",
			Message: fmt.Sprintf("failed to start process: %v", err),
			Err:     err,
		}
	}

	return &StartProcessResult{
		FunctionName: functionName,
		Started:      true,
		Message:      "process started successfully",
	}, nil
}
