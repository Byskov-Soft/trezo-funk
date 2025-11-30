package deployer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
)

func (e *DeploymentError) Error() string {
	return e.Message
}

// DeploymentService handles deployment business logic.
type DeploymentService struct {
	db        database.FunctionUpserter
	validator *validator.Validate
}

// New creates a new DeploymentService.
func New(db database.FunctionUpserter) *DeploymentService {
	return &DeploymentService{
		db:        db,
		validator: validator.New(),
	}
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

	// Perform database upsert
	result, err := s.db.UpsertFunction(ctx, req.Name, req.Description, req.Binary, req.EnvVars)
	if err != nil {
		return nil, &DeploymentError{
			Type:    ErrorTypeDatabase,
			Message: fmt.Sprintf("failed to deploy function: %v", err),
		}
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
		if err := json.Unmarshal([]byte(envVarsJSON), &envVars); err != nil {
			return nil, fmt.Errorf("invalid JSON in env field: %v", err)
		}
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

