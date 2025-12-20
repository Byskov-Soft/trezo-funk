package shared

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"trezo-funk/internal/database"
	"trezo-funk/internal/server/api/common"
	"trezo-funk/internal/server/service/bouncemanager"
	"trezo-funk/internal/server/service/runner"
	"trezo-funk/internal/utils"
)

// MaxRequestSize is the maximum size for request bodies (100 MB)
const MaxRequestSize = 100 * 1024 * 1024

// FunctionMetadataAndEnvVars contains function metadata and environment variables
type FunctionMetadataAndEnvVars struct {
	Metadata *database.FunctionMetadata
	EnvVars  map[string]string
}

// GetFunctionMetadataAndEnvVars retrieves function metadata and environment variables.
// It handles HTTP error responses for common error cases.
// Returns nil if an error response was written to the ResponseWriter.
func GetFunctionMetadataAndEnvVars(ctx context.Context, db *database.DB, w http.ResponseWriter, functionName string) *FunctionMetadataAndEnvVars {
	metadata, err := db.GetFunctionMetadata(ctx, functionName)
	if err != nil {
		if err.Error() == "function not found: "+functionName {
			utils.RespondError(w, http.StatusNotFound, "function not found: "+functionName)
			return nil
		}
		log.Printf("Failed to retrieve function metadata: %v", err)
		utils.RespondError(w, http.StatusInternalServerError, "internal server error")
		return nil
	}

	envVars, err := db.GetFunctionEnvVars(ctx, metadata.ID)
	if err != nil {
		log.Printf("Failed to retrieve function environment variables: %v", err)
		utils.RespondError(w, http.StatusInternalServerError, "internal server error")
		return nil
	}

	return &FunctionMetadataAndEnvVars{
		Metadata: metadata,
		EnvVars:  envVars,
	}
}

// CheckBounce checks if a request should be bounced based on environment variables.
// Returns true if the request should be bounced (and writes the error response).
func CheckBounce(w http.ResponseWriter, envVars map[string]string) bool {
	bounceMgr := bouncemanager.GetBounceManager()
	shouldBounce, bounceMsg := bounceMgr.Bounce(envVars)
	if shouldBounce {
		utils.RespondError(w, http.StatusServiceUnavailable, bounceMsg)
		return true
	}
	return false
}

// UpdateBounce updates the bounce manager after function execution.
func UpdateBounce(envVars map[string]string) {
	bounceMgr := bouncemanager.GetBounceManager()
	bounceMgr.Update(envVars)
}

// HandleExecutionError maps runner.ExecutionError types to HTTP status codes and writes the response.
// If the error includes function output, it will be included in the response.
func HandleExecutionError(w http.ResponseWriter, err error, functionName string) {
	if execErr, ok := err.(*runner.ExecutionError); ok {
		// If function output is available, try to include it in the response
		if execErr.Output != "" {
			var jsonOutput interface{}
			if err := json.Unmarshal([]byte(execErr.Output), &jsonOutput); err == nil {
				// Output is valid JSON, include it in the response
				// Determine status code based on error type
				statusCode := http.StatusInternalServerError
				switch execErr.Type {
				case "NotFound":
					statusCode = http.StatusNotFound
				case "Validation":
					statusCode = http.StatusBadRequest
				case "Timeout":
					statusCode = http.StatusRequestTimeout
				}
				// Return the function output as the response body
				common.RespondJSON(w, statusCode, jsonOutput)
				return
			}
			// Output exists but is not valid JSON, log it but don't include in response
			log.Printf("%s function returned non-JSON output on error: %s", functionName, execErr.Output)
		}

		// No output or invalid output, return standard error response
		switch execErr.Type {
		case "NotFound":
			log.Printf("%s function not found: %v", functionName, execErr)
			utils.RespondError(w, http.StatusNotFound, functionName+" function not deployed")
		case "Validation":
			log.Printf("%s function validation error: %v", functionName, execErr)
			utils.RespondError(w, http.StatusBadRequest, execErr.Message)
		case "Timeout":
			log.Printf("%s function execution timeout: %v", functionName, execErr)
			utils.RespondError(w, http.StatusRequestTimeout, functionName+" request timed out")
		default:
			log.Printf("%s function execution error: %v", functionName, execErr)
			utils.RespondError(w, http.StatusInternalServerError, functionName+" function execution failed")
		}
	} else {
		log.Printf("Unexpected error during %s function execution: %v", functionName, err)
		utils.RespondError(w, http.StatusInternalServerError, "internal server error")
	}
}

// HandleExecutionErrorSimple is a simpler version that doesn't handle JSON output in errors.
// Use this when you want standard error responses without checking for JSON output.
func HandleExecutionErrorSimple(w http.ResponseWriter, err error, functionName string) {
	if execErr, ok := err.(*runner.ExecutionError); ok {
		switch execErr.Type {
		case "NotFound":
			utils.RespondError(w, http.StatusNotFound, execErr.Message)
		case "Validation":
			utils.RespondError(w, http.StatusBadRequest, execErr.Message)
		case "Timeout":
			log.Printf("Function execution timeout: %v", execErr)
			utils.RespondError(w, http.StatusRequestTimeout, execErr.Message)
		default:
			log.Printf("Function execution error: %v", execErr)
			utils.RespondError(w, http.StatusInternalServerError, execErr.Message)
		}
	} else {
		log.Printf("Unexpected error during function execution: %v", err)
		utils.RespondError(w, http.StatusInternalServerError, "internal server error")
	}
}

// LimitRequestSize limits the request body size to the specified maximum.
func LimitRequestSize(r *http.Request, maxSize int64) {
	r.Body = http.MaxBytesReader(nil, r.Body, maxSize)
}

