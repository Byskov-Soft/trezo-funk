package deployer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"trezo-funk/internal/binary"
	"trezo-funk/internal/database"

	"github.com/go-playground/validator/v10"
)

const maxRequestSize = 100 * 1024 * 1024 // 100 MB

// DeploymentRequest represents the parsed deployment request data.
type DeploymentRequest struct {
	Name        string            `validate:"required,min=1,max=255"` // Function name (required, 1-255 chars)
	Description string                                                // Optional function description
	Binary      []byte                                                // Function binary data
	EnvVars     map[string]string                                     // Environment variables as key-value pairs
}

// DeploymentResult represents the result of a successful deployment.
type DeploymentResult struct {
	ID          int       // Function ID
	Name        string    // Function name
	Description string    // Function description
	CreatedAt   time.Time // Creation timestamp
	UpdatedAt   time.Time // Last update timestamp
	IsUpdate    bool      // True if this was an update to an existing function
}

// DeploymentError represents different types of deployment errors.
type DeploymentError struct {
	Type    ErrorType
	Message string
}

// ErrorType categorizes deployment errors.
type ErrorType int

const (
	ErrorTypeParse ErrorType = iota
	ErrorTypeValidation
	ErrorTypeDatabase
	ErrorTypeProcess
)

func (e *DeploymentError) Error() string {
	return e.Message
}

// ProcessRunner interface for starting and stopping processes
type ProcessRunner interface {
	StartProcess(ctx context.Context, functionID int, functionName string, binaryData []byte, envVars map[string]string) error
	StopProcess(ctx context.Context, functionID int, pid int) error
}

// ProcessManager interface for process-related database operations
type ProcessManager interface {
	GetProcessPID(ctx context.Context, functionID int) (*int, error)
}

// DeploymentService handles deployment business logic.
type DeploymentService struct {
	db             database.FunctionUpserter
	processManager ProcessManager
	processRunner  ProcessRunner
	validator      *validator.Validate
}

// New creates a new DeploymentService.
func New(db database.FunctionUpserter) *DeploymentService {
	return &DeploymentService{
		db:        db,
		validator: validator.New(),
	}
}

// SetProcessRunner sets the process runner for long-running process support.
func (s *DeploymentService) SetProcessRunner(processManager ProcessManager, processRunner ProcessRunner) {
	s.processManager = processManager
	s.processRunner = processRunner
}

// Deploy processes a deployment request and returns a result or error.
func (s *DeploymentService) Deploy(ctx context.Context, r *http.Request) (*DeploymentResult, *DeploymentError) {
	// Parse multipart form data
	req, err := s.parseRequest(r)
	if err != nil {
		return nil, &DeploymentError{
			Type:    ErrorTypeParse,
			Message: err.Error(),
		}
	}

	// Validate request
	if err := s.validateRequest(req); err != nil {
		return nil, &DeploymentError{
			Type:    ErrorTypeValidation,
			Message: err.Error(),
		}
	}

	// Check if this is a long-running process
	isLongRunning := s.isLongRunningProcess(req.EnvVars)
	log.Printf("Deployment for function '%s': isLongRunning=%v, processManager=%v, processRunner=%v", req.Name, isLongRunning, s.processManager != nil, s.processRunner != nil)

	// Check for and stop any existing running process before deployment
	// Processes must be stopped on re-deployment. If there's a PID in the database,
	// it means there's a running process that needs to be stopped.
	if s.processManager != nil && s.processRunner != nil {
		// Check if function exists by trying to get metadata
		// We'll use a type assertion to check if db implements GetFunctionMetadata
		if dbWithMetadata, ok := s.db.(interface {
			GetFunctionMetadata(ctx context.Context, name string) (*database.FunctionMetadata, error)
		}); ok {
			metadata, err := dbWithMetadata.GetFunctionMetadata(ctx, req.Name)
			if err == nil {
				log.Printf("Function '%s' exists (ID: %d), checking for existing running process", req.Name, metadata.ID)
				// Function exists, check for existing PID
				existingPID, err := s.processManager.GetProcessPID(ctx, metadata.ID)
				if err != nil {
					log.Printf("Error checking for existing PID for function '%s' (ID: %d): %v", req.Name, metadata.ID, err)
				} else if existingPID != nil {
					log.Printf("Found existing running process with PID %d for function '%s' (ID: %d), stopping it before deployment", *existingPID, req.Name, metadata.ID)
					// Stop existing process
					if err := s.processRunner.StopProcess(ctx, metadata.ID, *existingPID); err != nil {
						return nil, &DeploymentError{
							Type:    ErrorTypeProcess,
							Message: fmt.Sprintf("failed to stop existing process: %v", err),
						}
					}
					log.Printf("Successfully stopped existing process for function '%s'", req.Name)
				} else {
					log.Printf("No existing running process found for function '%s' (ID: %d)", req.Name, metadata.ID)
				}
			} else {
				log.Printf("Function '%s' does not exist yet (new deployment): %v", req.Name, err)
			}
		} else {
			log.Printf("Database does not implement GetFunctionMetadata interface, skipping existing process check")
		}
	}

	// Filter out PROCESS=true from envVars before storing in database
	envVarsForDB := make(map[string]string)
	for k, v := range req.EnvVars {
		if k != "PROCESS" {
			envVarsForDB[k] = v
		}
	}

	// Perform database upsert
	result, err := s.db.UpsertFunction(ctx, req.Name, req.Description, req.Binary, envVarsForDB)
	if err != nil {
		return nil, &DeploymentError{
			Type:    ErrorTypeDatabase,
			Message: fmt.Sprintf("failed to deploy function: %v", err),
		}
	}

	// If this is a long-running process, start it
	if isLongRunning && s.processRunner != nil {
		log.Printf("Starting long-running process for function '%s' (ID: %d)", result.Name, result.ID)
		if err := s.processRunner.StartProcess(ctx, result.ID, result.Name, req.Binary, req.EnvVars); err != nil {
			log.Printf("Failed to start long-running process for function '%s': %v", result.Name, err)
			return nil, &DeploymentError{
				Type:    ErrorTypeProcess,
				Message: fmt.Sprintf("failed to start long-running process: %v", err),
			}
		}
		log.Printf("Successfully started long-running process for function '%s' (ID: %d)", result.Name, result.ID)
	} else if isLongRunning {
		log.Printf("WARNING: Long-running process detected for function '%s' but processRunner is nil", result.Name)
	} else {
		log.Printf("Function '%s' is not a long-running process (PROCESS != true)", result.Name)
	}

	return &DeploymentResult{
		ID:          result.ID,
		Name:        result.Name,
		Description: result.Description,
		CreatedAt:   result.CreatedAt,
		UpdatedAt:   result.UpdatedAt,
		IsUpdate:    result.IsUpdate,
	}, nil
}

// parseRequest parses the multipart form and extracts all fields into a DeploymentRequest.
func (s *DeploymentService) parseRequest(r *http.Request) (*DeploymentRequest, error) {
	// Limit request size
	r.Body = http.MaxBytesReader(nil, r.Body, maxRequestSize)

	// Parse multipart form
	if err := r.ParseMultipartForm(maxRequestSize); err != nil {
		if err == http.ErrNotMultipart {
			return nil, errors.New("request must be multipart/form-data")
		}
		return nil, errors.New("request body too large")
	}
	defer r.MultipartForm.RemoveAll()

	// Extract name
	name := r.FormValue("name")
	if name == "" {
		return nil, errors.New("name field is required")
	}

	// Extract description (optional)
	description := r.FormValue("description")

	// Extract binary file
	file, _, err := r.FormFile("file")
	if err != nil {
		if err == http.ErrMissingFile {
			return nil, errors.New("file field is required")
		}
		return nil, fmt.Errorf("failed to read file: %v", err)
	}
	defer file.Close()

	// Read binary data
	binaryData, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read file data: %v", err)
	}

	// Check if file is empty
	if len(binaryData) == 0 {
		return nil, errors.New("file cannot be empty")
	}

	// Validate binary format using binary library
	binary.ValidateBinaryInMemory(binaryData)

	// Extract and parse environment variables
	envVarsJSON := r.FormValue("env")
	envVars := make(map[string]string)

	if envVarsJSON != "" {
		log.Printf("Parsing environment variables from request: %s", envVarsJSON)
		if err := json.Unmarshal([]byte(envVarsJSON), &envVars); err != nil {
			return nil, fmt.Errorf("invalid JSON in env field: %v", err)
		}
		log.Printf("Parsed %d environment variables: %v", len(envVars), envVars)
	} else {
		log.Printf("No environment variables provided in request")
	}

	return &DeploymentRequest{
		Name:        name,
		Description: description,
		Binary:      binaryData,
		EnvVars:     envVars,
	}, nil
}

// validateRequest validates the DeploymentRequest using the validator.
func (s *DeploymentService) validateRequest(req *DeploymentRequest) error {
	if err := s.validator.Struct(req); err != nil {
		// Format validation errors
		errorMsg := "validation failed"
		if validationErrs, ok := err.(interface {
			Error() string
		}); ok {
			errorMsg = validationErrs.Error()
		} else {
			errorMsg = err.Error()
		}
		return errors.New(errorMsg)
	}
	return nil
}

// isLongRunningProcess checks if PROCESS=true is set in environment variables.
func (s *DeploymentService) isLongRunningProcess(envVars map[string]string) bool {
	processValue, exists := envVars["PROCESS"]
	isLongRunning := processValue == "true"
	log.Printf("Checking if long-running process: PROCESS env var exists=%v, value='%s', isLongRunning=%v", exists, processValue, isLongRunning)
	return isLongRunning
}

