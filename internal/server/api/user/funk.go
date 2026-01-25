package user

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"

	"trezo-funk/internal/config"
	"trezo-funk/internal/database"
	"trezo-funk/internal/server/api/user/shared"
	"trezo-funk/internal/server/service/internalkeymanager"
	"trezo-funk/internal/server/service/jwtmanager"
	"trezo-funk/internal/server/service/runner"
	"trezo-funk/internal/utils"

	"github.com/go-chi/chi/v5"
)

// Funk executes a deployed function by name.
// It handles HTTP request/response concerns and delegates execution to the runner.
// POST /api/funk/{function-name}
func Funk(db *database.DB, cfg *config.Config, ikm *internalkeymanager.InternalKeyManager, jwtMgr *jwtmanager.JWTManager) http.HandlerFunc {
	functionRunner := runner.NewFunctionRunner(db, cfg, ikm)

	return func(w http.ResponseWriter, r *http.Request) {
		// Limit request size
		shared.LimitRequestSize(r, shared.MaxRequestSize)

		// Extract function name from URL path
		functionName := chi.URLParam(r, "function-name")
		if functionName == "" {
			utils.RespondError(w, http.StatusBadRequest, "function name is required")
			return
		}

		// Check if function exists and get metadata (will be reused for internal check)
		ctx := r.Context()
		funcData := shared.GetFunctionMetadataAndEnvVars(ctx, db, w, functionName)
		if funcData == nil {
			return
		}

		// Check bounce before execution
		if shared.CheckBounce(w, funcData.EnvVars) {
			return
		}

		// Authenticate based on request context (INTERNAL_KEY header presence)
		// If INTERNAL_KEY header is provided → validate as internal key (function-to-function call)
		// If INTERNAL_KEY header is absent → check if function is internal, then require JWT authentication

		// Check for INTERNAL_KEY header first
		internalKey := r.Header.Get("INTERNAL_KEY")
		var userID string // Will be populated from JWT if authenticated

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
			// funcData.EnvVars already retrieved above for bounce check

			// Check if function is internal (has META_TYPE=internal in environment variables)
			isInternal := false
			if metaType, exists := funcData.EnvVars["META_TYPE"]; exists {
				isInternal = metaType == "internal"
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

				claims, err := jwtMgr.ValidateToken(token)
				if err != nil {
					log.Printf("Function '%s' called with invalid JWT token: %v", functionName, err)
					utils.RespondError(w, http.StatusUnauthorized, "unauthorized")
					return
				}

				// Extract user ID from JWT claims
				userID = claims.UserID
				if userID == "" {
					log.Printf("Function '%s' called with JWT containing empty user ID", functionName)
					utils.RespondError(w, http.StatusUnauthorized, "invalid user ID in token")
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
		result, err := functionRunner.Run(r.Context(), functionName, requestData, userID)
		
		// Update bounce manager after execution (regardless of success or failure)
		shared.UpdateBounce(funcData.EnvVars)
		
		if err != nil {
			shared.HandleExecutionError(w, err, functionName)
			return
		}

		// Return validated JSON output with proper Content-Type
		// Note: result.Output is already JSON, so we write it directly
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(result.Output)); err != nil {
			log.Printf("Failed to write response: %v", err)
		}

		// Defer cleanup of old binary files (keep only latest) after response is sent
		go functionRunner.CleanupOldBinaries(result.Metadata.ID)
	}
}

// isJWTFormat checks if a token string has JWT format (three dot-separated parts)
func isJWTFormat(token string) bool {
	parts := strings.Split(token, ".")
	return len(parts) == 3
}
