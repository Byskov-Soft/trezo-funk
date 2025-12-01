package api

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	"trezo-funk/internal/config"
	"trezo-funk/internal/database"
	"trezo-funk/internal/server/service/runner"
	"trezo-funk/internal/utils"

	"github.com/go-chi/chi/v5"
)

const maxRequestSize = 100 * 1024 * 1024 // 100 MB

// Funk executes a deployed function by name.
// It handles HTTP request/response concerns and delegates execution to the runner.
// POST /api/funk/{function-name}
func Funk(db *database.DB, cfg *config.Config) http.HandlerFunc {
	functionRunner := runner.NewFunctionRunner(db, cfg)

	return func(w http.ResponseWriter, r *http.Request) {
		// Limit request size
		r.Body = http.MaxBytesReader(w, r.Body, maxRequestSize)

		// Extract function name from URL path
		functionName := chi.URLParam(r, "function-name")
		if functionName == "" {
			utils.RespondError(w, http.StatusBadRequest, "function name is required")
			return
		}

		// Read and parse request body as JSON
		requestBody, err := io.ReadAll(r.Body)
		if err != nil {
			log.Printf("Failed to read request body: %v", err)
			utils.RespondError(w, http.StatusBadRequest, "failed to read request body")
			return
		}

		// Parse JSON request body
		var requestData map[string]any
		if err := json.Unmarshal(requestBody, &requestData); err != nil {
			log.Printf("Failed to parse request body as JSON: %v", err)
			utils.RespondError(w, http.StatusBadRequest, "request body must be valid JSON")
			return
		}

		// Execute function using the runner
		result, err := functionRunner.Run(r.Context(), functionName, requestData)
		if err != nil {
			// Handle different types of execution errors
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
			return
		}

		// Return validated JSON output with proper Content-Type
		// Note: result.Output is already JSON, so we write it directly
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(result.Output))

		// Defer cleanup of old binary files (keep only latest) after response is sent
		go functionRunner.CleanupOldBinaries(result.Metadata.ID)
	}
}
