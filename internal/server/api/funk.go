package api

import (
	"crypto/subtle"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"

	"trezo-funk/internal/config"
	"trezo-funk/internal/database"
	"trezo-funk/internal/server/service/internalkeymanager"
	"trezo-funk/internal/server/service/jwtmanager"
	"trezo-funk/internal/server/service/runner"
	"trezo-funk/internal/utils"

	"github.com/go-chi/chi/v5"
)

const maxRequestSize = 100 * 1024 * 1024 // 100 MB

// Funk executes a deployed function by name.
// It handles HTTP request/response concerns and delegates execution to the runner.
// POST /api/funk/{function-name}
func Funk(db *database.DB, cfg *config.Config, ikm *internalkeymanager.InternalKeyManager, jwtMgr *jwtmanager.JWTManager) http.HandlerFunc {
	functionRunner := runner.NewFunctionRunner(db, cfg, ikm)

	return func(w http.ResponseWriter, r *http.Request) {
		// Limit request size
		r.Body = http.MaxBytesReader(w, r.Body, maxRequestSize)

		// Extract function name from URL path
		functionName := chi.URLParam(r, "function-name")
		if functionName == "" {
			utils.RespondError(w, http.StatusBadRequest, "function name is required")
			return
		}

		// Check if function exists and get metadata (will be reused for internal check)
		ctx := r.Context()
		metadata, err := db.GetFunctionMetadata(ctx, functionName)
		if err != nil {
			if err.Error() == "function not found: "+functionName {
				utils.RespondError(w, http.StatusNotFound, "function not found: "+functionName)
				return
			}
			log.Printf("Failed to retrieve function metadata: %v", err)
			utils.RespondError(w, http.StatusInternalServerError, "internal server error")
			return
		}

		// Authenticate based on request context (INTERNAL_KEY header presence)
		// If INTERNAL_KEY header is provided → validate as internal key (function-to-function call)
		// If INTERNAL_KEY header is absent → check if function is internal, then require JWT authentication

		// Check for INTERNAL_KEY header first
		internalKey := r.Header.Get("INTERNAL_KEY")
		if internalKey == "" {
			// Try Authorization: Bearer <key> header for internal key
			authHeader := r.Header.Get("Authorization")
			if strings.HasPrefix(authHeader, "Bearer ") {
				potentialKey := strings.TrimPrefix(authHeader, "Bearer ")
				// Check if it's an internal key (64 hex chars) or JWT (3 dot-separated parts)
				if isJWTFormat(potentialKey) {
					// It's a JWT, handle below
					internalKey = ""
				} else {
					// Assume it's an internal key
					internalKey = potentialKey
				}
			}
		}

		if internalKey != "" {
			// Function-to-function call - validate internal key
			if ikm == nil {
				log.Printf("Function '%s' called with INTERNAL_KEY but InternalKeyManager is not available", functionName)
				utils.RespondError(w, http.StatusInternalServerError, "internal server error")
				return
			}

			// Validate internal key
			valid, err := ikm.ValidateKey(internalKey)
			if err != nil {
				log.Printf("Error validating internal key: %v", err)
				utils.RespondError(w, http.StatusInternalServerError, "internal server error")
				return
			}

			if !valid {
				log.Printf("Function '%s' called with invalid internal key", functionName)
				utils.RespondError(w, http.StatusUnauthorized, "unauthorized")
				return
			}
		} else {
			// End-user call - require JWT authentication
			// But first check if function is internal (requires INTERNAL_KEY)
			// Get environment variables to check if function is internal
			envVars, err := db.GetFunctionEnvVars(ctx, metadata.ID)
			if err != nil {
				log.Printf("Failed to retrieve function environment variables for internal check: %v", err)
				utils.RespondError(w, http.StatusInternalServerError, "internal server error")
				return
			}

			// Check if function is internal (has INTERNAL=true or INTERNAL=1 in environment variables)
			isInternal := false
			if internalVal, exists := envVars["INTERNAL"]; exists {
				isInternal = internalVal == "true" || internalVal == "1"
			}

			// If function is internal and no INTERNAL_KEY provided, return 401
			if isInternal {
				log.Printf("Internal function '%s' called without INTERNAL_KEY header", functionName)
				utils.RespondError(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			// Skip authentication if disabled
			if !cfg.Auth.DisableAuth {
				// Get Authorization header
				authHeader := r.Header.Get("Authorization")
				if authHeader == "" {
					log.Printf("Function '%s' called without Authorization header", functionName)
					utils.RespondError(w, http.StatusUnauthorized, "unauthorized")
					return
				}

				// Check Bearer prefix (case-sensitive)
				if !strings.HasPrefix(authHeader, "Bearer ") {
					log.Printf("Function '%s' called with invalid Authorization header format", functionName)
					utils.RespondError(w, http.StatusUnauthorized, "unauthorized")
					return
				}

				// Extract token
				token := strings.TrimPrefix(authHeader, "Bearer ")

				// Check if token is JWT format (three dot-separated parts)
				if !isJWTFormat(token) {
					log.Printf("Function '%s' called with non-JWT token (JWT required for end-user calls)", functionName)
					utils.RespondError(w, http.StatusUnauthorized, "unauthorized")
					return
				}

				// Validate JWT token
				if jwtMgr == nil {
					log.Printf("Function '%s' called with JWT but JWT manager is not configured", functionName)
					utils.RespondError(w, http.StatusServiceUnavailable, "JWT authentication is not configured")
					return
				}

				_, err := jwtMgr.ValidateToken(token)
				if err != nil {
					log.Printf("Function '%s' called with invalid JWT token: %v", functionName, err)
					utils.RespondError(w, http.StatusUnauthorized, "unauthorized")
					return
				}
			}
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

// secureCompare performs constant-time string comparison
func secureCompare(a, b string) bool {
	// If lengths differ, still do comparison to maintain constant time
	// subtle.ConstantTimeCompare requires equal length, so we pad if needed
	if len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// isJWTFormat checks if a token string has JWT format (three dot-separated parts)
func isJWTFormat(token string) bool {
	parts := strings.Split(token, ".")
	return len(parts) == 3
}
