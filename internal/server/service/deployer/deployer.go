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

// checkExistingFunction checks if a function exists and returns its metadata.
func (s *DeploymentService) checkExistingFunction(ctx context.Context, name string) (*database.FunctionMetadata, error) {
	// Check if db implements GetFunctionMetadata interface
	dbWithMetadata, ok := s.db.(interface {
		GetFunctionMetadata(ctx context.Context, name string) (*database.FunctionMetadata, error)
	})
	if !ok {
		return nil, errors.New("database does not implement GetFunctionMetadata interface")
	}

	metadata, err := dbWithMetadata.GetFunctionMetadata(ctx, name)
	if err != nil {
		return nil, err
	}

	return metadata, nil
}

// stopExistingProcess stops an existing running process for a function.
func (s *DeploymentService) stopExistingProcess(ctx context.Context, functionID int, functionName string) error {
	if s.processManager == nil || s.processRunner == nil {
		return nil // No process management available, skip
	}

	// Check for existing PID
	existingPID, err := s.processManager.GetProcessPID(ctx, functionID)
	if err != nil {
		log.Printf("Error checking for existing PID for function '%s' (ID: %d): %v", functionName, functionID, err)
		return nil // Non-fatal error, continue deployment
	}

	if existingPID != nil {
		log.Printf("Found existing running process with PID %d for function '%s' (ID: %d), stopping it before deployment", *existingPID, functionName, functionID)
		if err := s.processRunner.StopProcess(ctx, functionID, *existingPID); err != nil {
			return fmt.Errorf("failed to stop existing process: %v", err)
		}
		log.Printf("Successfully stopped existing process for function '%s'", functionName)
	} else {
		log.Printf("No existing running process found for function '%s' (ID: %d)", functionName, functionID)
	}

	return nil
}

// startLongRunningProcess starts a long-running process for a function.
func (s *DeploymentService) startLongRunningProcess(ctx context.Context, functionID int, functionName string, binaryData []byte, envVars map[string]string) error {
	if s.processRunner == nil {
		log.Printf("WARNING: Long-running process detected for function '%s' but processRunner is nil", functionName)
		return nil // Non-fatal, just log warning
	}

	log.Printf("Starting long-running process for function '%s' (ID: %d)", functionName, functionID)
	if err := s.processRunner.StartProcess(ctx, functionID, functionName, binaryData, envVars); err != nil {
		log.Printf("Failed to start long-running process for function '%s': %v", functionName, err)
		return fmt.Errorf("failed to start long-running process: %v", err)
	}
	log.Printf("Successfully started long-running process for function '%s' (ID: %d)", functionName, functionID)

	return nil
}

// validateMetaType validates that META_TYPE is present and has a valid value.
func (s *DeploymentService) validateMetaType(envVars map[string]string) error {
	metaType, exists := envVars["META_TYPE"]
	if !exists {
		return errors.New("META_TYPE is required for all deployments")
	}

	validTypes := map[string]bool{
		"default":       true,
		"process":       true,
		"upload-handler": true,
		"internal":      true,
	}

	if !validTypes[metaType] {
		return fmt.Errorf("META_TYPE must be one of: default, process, upload-handler (got: %s)", metaType)
	}

	return nil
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
	if err := s.validateDeploymentRequest(req); err != nil {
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
		metadata, err := s.checkExistingFunction(ctx, req.Name)
		if err == nil {
			log.Printf("Function '%s' exists (ID: %d), checking for existing running process", req.Name, metadata.ID)
			if err := s.stopExistingProcess(ctx, metadata.ID, req.Name); err != nil {
				return nil, &DeploymentError{
					Type:    ErrorTypeProcess,
					Message: err.Error(),
				}
			}
		} else {
			log.Printf("Function '%s' does not exist yet (new deployment): %v", req.Name, err)
		}
	}

	// Store all environment variables including metadata (no filtering)
	envVarsForDB := req.EnvVars

	// Perform database upsert
	result, err := s.db.UpsertFunction(ctx, req.Name, req.Description, req.Binary, envVarsForDB)
	if err != nil {
		return nil, &DeploymentError{
			Type:    ErrorTypeDatabase,
			Message: fmt.Sprintf("failed to deploy function: %v", err),
		}
	}

	// If this is a long-running process, start it
	if isLongRunning {
		if err := s.startLongRunningProcess(ctx, result.ID, result.Name, req.Binary, req.EnvVars); err != nil {
			return nil, &DeploymentError{
				Type:    ErrorTypeProcess,
				Message: err.Error(),
			}
		}
	} else {
		log.Printf("Function '%s' is not a long-running process (META_TYPE != process)", result.Name)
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

// parseMultipartForm parses the multipart form and sets size limits.
func (s *DeploymentService) parseMultipartForm(r *http.Request) error {
	// Limit request size
	r.Body = http.MaxBytesReader(nil, r.Body, maxRequestSize)

	// Parse multipart form
	if err := r.ParseMultipartForm(maxRequestSize); err != nil {
		if err == http.ErrNotMultipart {
			return errors.New("request must be multipart/form-data")
		}
		return errors.New("request body too large")
	}
	return nil
}

// extractFormFields extracts name and description fields from the form.
func (s *DeploymentService) extractFormFields(r *http.Request) (name string, description string, error error) {
	name = r.FormValue("name")
	if name == "" {
		return "", "", errors.New("name field is required")
	}
	description = r.FormValue("description")
	return name, description, nil
}

// validateBinaryData validates binary data format and size.
func (s *DeploymentService) validateBinaryData(binaryData []byte) error {
	// Check if file is empty
	if len(binaryData) == 0 {
		return errors.New("file cannot be empty")
	}

	// Validate binary format using binary library
	binary.ValidateBinaryInMemory(binaryData)

	return nil
}

// extractBinaryFile extracts the binary file from the form.
func (s *DeploymentService) extractBinaryFile(r *http.Request) ([]byte, error) {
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

	// Validate binary data
	if err := s.validateBinaryData(binaryData); err != nil {
		return nil, err
	}

	return binaryData, nil
}

// validateEnvironmentVariables validates environment variables format.
func (s *DeploymentService) validateEnvironmentVariables(envVars map[string]string) error {
	// Environment variables are validated during JSON parsing
	// Additional validation can be added here if needed
	return nil
}

// extractEnvironmentVariables extracts and parses environment variables from the form.
func (s *DeploymentService) extractEnvironmentVariables(r *http.Request) (map[string]string, error) {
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

	// Validate environment variables
	if err := s.validateEnvironmentVariables(envVars); err != nil {
		return nil, err
	}

	return envVars, nil
}

// parseRequest parses the multipart form and extracts all fields into a DeploymentRequest.
func (s *DeploymentService) parseRequest(r *http.Request) (*DeploymentRequest, error) {
	// Parse multipart form
	if err := s.parseMultipartForm(r); err != nil {
		return nil, err
	}
	defer func() {
		if err := r.MultipartForm.RemoveAll(); err != nil {
			log.Printf("Failed to remove multipart form: %v", err)
		}
	}()

	// Extract form fields
	name, description, err := s.extractFormFields(r)
	if err != nil {
		return nil, err
	}

	// Extract binary file
	binaryData, err := s.extractBinaryFile(r)
	if err != nil {
		return nil, err
	}

	// Extract environment variables
	envVars, err := s.extractEnvironmentVariables(r)
	if err != nil {
		return nil, err
	}

	return &DeploymentRequest{
		Name:        name,
		Description: description,
		Binary:      binaryData,
		EnvVars:     envVars,
	}, nil
}

// validateDeploymentRequest validates the DeploymentRequest using the validator.
func (s *DeploymentService) validateDeploymentRequest(req *DeploymentRequest) error {
	if err := s.validator.Struct(req); err != nil {
		// Format validation errors
		var errorMsg string
		if validationErrs, ok := err.(interface {
			Error() string
		}); ok {
			errorMsg = validationErrs.Error()
		} else {
			errorMsg = err.Error()
		}
		return errors.New(errorMsg)
	}

	// Validate META_TYPE is present and has a valid value
	if err := s.validateMetaType(req.EnvVars); err != nil {
		return err
	}

	// Block deployment of "auth-login" function with META_TYPE=process
	if req.Name == "auth-login" {
		if s.isLongRunningProcess(req.EnvVars) {
			return errors.New("auth-login function cannot be deployed as a long-running process (META_TYPE=process)")
		}
	}

	// Block deployment of "auth-sign-up" function with META_TYPE=process
	if req.Name == "auth-sign-up" {
		if s.isLongRunningProcess(req.EnvVars) {
			return errors.New("auth-sign-up function cannot be deployed as a long-running process (META_TYPE=process)")
		}
	}

	return nil
}

// isLongRunningProcess checks if META_TYPE=process is set in environment variables.
func (s *DeploymentService) isLongRunningProcess(envVars map[string]string) bool {
	metaType, exists := envVars["META_TYPE"]
	isLongRunning := exists && metaType == "process"
	log.Printf("Checking if long-running process: META_TYPE env var exists=%v, value='%s', isLongRunning=%v", exists, metaType, isLongRunning)
	return isLongRunning
}

