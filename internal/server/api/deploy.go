package api

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"trezo-funk/internal/database"
	"trezo-funk/internal/server/service/deployer"
)

// DeployResponse represents the response structure for a successful deployment.
// It includes the function ID, metadata, timestamps, and whether this was an update or new deployment.
type DeployResponse struct {
	ID          int       `json:"id"`          // Function ID
	Name        string    `json:"name"`        // Function name
	Description string    `json:"description"` // Function description
	CreatedAt   time.Time `json:"created_at"`  // Creation timestamp
	UpdatedAt   time.Time `json:"updated_at"`  // Last update timestamp
	IsUpdate    bool      `json:"is_update"`   // True if this was an update to an existing function
}

// ErrorResponse represents an error response returned when deployment fails.
type ErrorResponse struct {
	Error string `json:"error"` // Error message
}

// Deploy handles POST /api/deploy requests for uploading function binaries and environment variables.
// It accepts multipart/form-data with the following fields:
//   - "name": function name (required, validated)
//   - "description": optional function description
//   - "file": binary file (required, non-empty)
//   - "env": JSON object with environment variables (optional)
//
// The endpoint supports upsert behavior: if a function with the same name exists,
// it will be replaced with the new binary and environment variables.
// Request body size is limited to 100 MB.
func Deploy(db *database.DB, processManager deployer.ProcessManager, processRunner deployer.ProcessRunner) http.HandlerFunc {
	service := deployer.New(db)
	if processManager != nil && processRunner != nil {
		service.SetProcessRunner(processManager, processRunner)
		log.Printf("Deploy handler created with process services: processManager=%v, processRunner=%v", true, true)
	} else {
		log.Printf("Deploy handler created WITHOUT process services: processManager=%v, processRunner=%v", processManager != nil, processRunner != nil)
	}

	return func(w http.ResponseWriter, r *http.Request) {
		// Create context with timeout
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()

		// Delegate to deployment service
		result, deployErr := service.Deploy(ctx, r)
		if deployErr != nil {
			handleDeploymentError(w, deployErr)
			return
		}

		// Format and send success response
		response := DeployResponse{
			ID:          result.ID,
			Name:        result.Name,
			Description: result.Description,
			CreatedAt:   result.CreatedAt,
			UpdatedAt:   result.UpdatedAt,
			IsUpdate:    result.IsUpdate,
		}

		statusCode := http.StatusCreated
		if result.IsUpdate {
			statusCode = http.StatusOK
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(response)
	}
}

// handleDeploymentError maps deployment service errors to HTTP responses.
func handleDeploymentError(w http.ResponseWriter, err *deployer.DeploymentError) {
	var statusCode int
	switch err.Type {
	case deployer.ErrorTypeParse, deployer.ErrorTypeValidation:
		statusCode = http.StatusBadRequest
	case deployer.ErrorTypeDatabase:
		statusCode = http.StatusInternalServerError
		log.Printf("Deployment database error: %v", err)
	case deployer.ErrorTypeProcess:
		statusCode = http.StatusInternalServerError
		log.Printf("Deployment process error: %v", err)
	default:
		statusCode = http.StatusInternalServerError
		log.Printf("Unknown deployment error: %v", err)
	}

	respondError(w, statusCode, err.Message)
}

// respondError writes an error response with the given status code and message.
func respondError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(ErrorResponse{Error: message})
}

