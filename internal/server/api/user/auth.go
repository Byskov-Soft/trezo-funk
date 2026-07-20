package user

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"trezo-funk/internal/config"
	"trezo-funk/internal/database"
	"trezo-funk/internal/server/api/common"
	"trezo-funk/internal/server/api/user/shared"
	"trezo-funk/internal/server/service/internalkeymanager"
	"trezo-funk/internal/server/service/jwtmanager"
	"trezo-funk/internal/server/service/runner"
	"trezo-funk/internal/utils"
)

// LoginRequest represents the login request body
type LoginRequest struct {
	Data map[string]interface{} `json:"data"`
}

// LoginResponse represents the successful login response
type LoginResponse struct {
	Token  string `json:"token"`
	UserID string `json:"user_id"`
}

// LoginErrorResponse represents the login error response
type LoginErrorResponse struct {
	Error  string `json:"error"`
	Reason string `json:"reason,omitempty"`
}

// LoginFunctionResponse represents the response from the login auth-login function
type LoginFunctionResponse struct {
	Login  string                 `json:"login"`
	UserID string                 `json:"user_id"`
	Claims map[string]interface{} `json:"claims,omitempty"`
	Reason string                 `json:"reason,omitempty"`
}

// parseAuthRequest reads and parses the JSON request body, extracting the "data" field.
// It limits request size to 100 MB and returns standardized error responses for parsing failures.
func parseAuthRequest(r *http.Request) (map[string]interface{}, error) {
	// Limit request size
	shared.LimitRequestSize(r, shared.MaxRequestSize)

	// Read request body
	requestBody, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("Failed to read request body: %v", err)
		return nil, err
	}

	// Parse JSON request body
	var authReq struct {
		Data map[string]interface{} `json:"data"`
	}
	if err := json.Unmarshal(requestBody, &authReq); err != nil {
		log.Printf("Failed to parse request body as JSON: %v", err)
		return nil, err
	}

	return authReq.Data, nil
}


// Login handles user authentication by executing the "auth-login" function and issuing JWT tokens
// POST /api/auth/login
func Login(db *database.DB, cfg *config.Config, ikm *internalkeymanager.InternalKeyManager, jwtMgr *jwtmanager.JWTManager) http.HandlerFunc {
	functionRunner := runner.NewFunctionRunner(db, cfg, ikm)

	return func(w http.ResponseWriter, r *http.Request) {
		// Check if JWT manager is available
		if jwtMgr == nil {
			log.Printf("JWT manager is not configured (JWT_SECRET not set)")
			utils.RespondError(w, http.StatusServiceUnavailable, "JWT authentication is not configured")
			return
		}

		// Parse request body first to validate JSON before querying database
		requestDataMap, err := parseAuthRequest(r)
		if err != nil {
			utils.RespondError(w, http.StatusBadRequest, "failed to read request body")
			return
		}

		// Get auth-login function metadata and environment variables for bounce check
		ctx := r.Context()
		// Special case: auth-login function not found should return 503, not 404
		metadata, err := db.GetFunctionMetadata(ctx, "auth-login")
		if err != nil {
			if err.Error() == "Function not found: auth-login" {
				utils.RespondError(w, http.StatusServiceUnavailable, "auth-login function not deployed")
				return
			}
			log.Printf("Failed to retrieve auth-login function metadata: %v", err)
			utils.RespondError(w, http.StatusInternalServerError, "internal server error")
			return
		}

		envVars, err := db.GetFunctionEnvVars(ctx, metadata.ID)
		if err != nil {
			log.Printf("Failed to retrieve auth-login function environment variables for bounce check: %v", err)
			utils.RespondError(w, http.StatusInternalServerError, "internal server error")
			return
		}

		funcData := &shared.FunctionMetadataAndEnvVars{
			Metadata: metadata,
			EnvVars:  envVars,
		}

		// Check bounce before execution
		if shared.CheckBounce(w, funcData.EnvVars) {
			return
		}

		// Prepare request data for auth-login function execution
		requestData := map[string]interface{}{
			"data": requestDataMap,
		}

		// Execute auth-login function
		result, err := functionRunner.Run(ctx, "auth-login", requestData, "")
		
		// Update bounce manager after execution (regardless of success or failure)
		shared.UpdateBounce(funcData.EnvVars)
		if err != nil {
			shared.HandleExecutionError(w, err, "auth-login")
			return
		}

		// Parse login auth-login function response - first check if it's valid JSON
		var rawResponse map[string]interface{}
		if err := json.Unmarshal([]byte(result.Output), &rawResponse); err != nil {
			log.Printf("Failed to parse auth-login function response as JSON: %v", err)
			log.Printf("Login function output: %s", result.Output)
			utils.RespondError(w, http.StatusInternalServerError, "auth-login function returned invalid JSON response")
			return
		}

		// Check if 'login' field exists
		loginValue, hasLoginField := rawResponse["login"]
		if !hasLoginField {
			log.Printf("Login function returned invalid response: missing 'login' field")
			log.Printf("Login function output: %s", result.Output)
			utils.RespondError(w, http.StatusInternalServerError, "auth-login function returned invalid response: missing required 'login' field")
			return
		}

		// Parse into structured response for easier access
		var loginResp LoginFunctionResponse
		if err := json.Unmarshal([]byte(result.Output), &loginResp); err != nil {
			// This shouldn't happen since we already validated JSON, but handle it anyway
			log.Printf("Failed to parse login function response into struct: %v", err)
			log.Printf("Login function output: %s", result.Output)
			utils.RespondError(w, http.StatusInternalServerError, "auth-login function returned invalid response format")
			return
		}

		// Check login status
		if loginResp.Login != "success" {
			// Check if it's a valid failure response
			if loginResp.Login == "failure" {
				// Login failed - return 401
				errorResp := LoginErrorResponse{
					Error:  "authentication failed",
					Reason: loginResp.Reason,
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				if err := json.NewEncoder(w).Encode(errorResp); err != nil {
					log.Printf("Failed to encode error response: %v", err)
				}
				return
			}
			// Invalid login value (not "success" or "failure")
			log.Printf("Login function returned invalid 'login' value: %q (expected 'success' or 'failure')", loginValue)
			log.Printf("Login function output: %s", result.Output)
			utils.RespondError(w, http.StatusInternalServerError, fmt.Sprintf("auth-login function returned invalid 'login' value: %q (expected 'success' or 'failure')", loginValue))
			return
		}

		// Validate user_id is present
		if loginResp.UserID == "" {
			log.Printf("Login function returned success but missing user_id")
			utils.RespondError(w, http.StatusInternalServerError, "auth-login function returned invalid response: missing user_id")
			return
		}

		// Generate JWT token
		token, err := jwtMgr.GenerateToken(loginResp.UserID, loginResp.Claims)
		if err != nil {
			log.Printf("Failed to generate JWT token: %v", err)
			utils.RespondError(w, http.StatusInternalServerError, "failed to generate authentication token")
			return
		}

		// Return token
		response := LoginResponse{
			Token:  token,
			UserID: loginResp.UserID,
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := json.NewEncoder(w).Encode(response); err != nil {
			log.Printf("Failed to encode login response: %v", err)
		}
	}
}

// SignUp handles user registration by executing the "auth-sign-up" function
// POST /api/auth/sign-up
func SignUp(db *database.DB, cfg *config.Config, ikm *internalkeymanager.InternalKeyManager) http.HandlerFunc {
	functionRunner := runner.NewFunctionRunner(db, cfg, ikm)

	return func(w http.ResponseWriter, r *http.Request) {
		// Parse request body first to validate JSON before querying database
		requestDataMap, err := parseAuthRequest(r)
		if err != nil {
			utils.RespondError(w, http.StatusBadRequest, "failed to read request body")
			return
		}

		// Get auth-sign-up function metadata and environment variables for bounce check
		ctx := r.Context()
		funcData := shared.GetFunctionMetadataAndEnvVars(ctx, db, w, "auth-sign-up")
		if funcData == nil {
			return
		}

		// Check bounce before execution
		if shared.CheckBounce(w, funcData.EnvVars) {
			return
		}

		// Prepare request data for function execution
		requestData := map[string]interface{}{
			"data": requestDataMap,
		}

		// Execute auth-sign-up function
		result, err := functionRunner.Run(ctx, "auth-sign-up", requestData, "")
		
		// Update bounce manager after execution (regardless of success or failure)
		shared.UpdateBounce(funcData.EnvVars)
		if err != nil {
			shared.HandleExecutionError(w, err, "auth-sign-up")
			return
		}

		// Validate that output is valid JSON
		var jsonOutput interface{}
		if err := json.Unmarshal([]byte(result.Output), &jsonOutput); err != nil {
			log.Printf("Failed to parse auth-sign-up function response as JSON: %v", err)
			log.Printf("auth-sign-up function output: %s", result.Output)
			utils.RespondError(w, http.StatusInternalServerError, "auth-sign-up function returned invalid JSON output")
			return
		}

		// Return function output as-is (no format restrictions)
		common.RespondJSON(w, http.StatusOK, jsonOutput)
	}
}

