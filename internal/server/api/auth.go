package api

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"trezo-funk/internal/config"
	"trezo-funk/internal/database"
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
	Token string `json:"token"`
}

// LoginErrorResponse represents the login error response
type LoginErrorResponse struct {
	Error  string `json:"error"`
	Reason string `json:"reason,omitempty"`
}

// LoginFunctionResponse represents the response from the login function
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
	r.Body = http.MaxBytesReader(nil, r.Body, 100*1024*1024) // 100 MB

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

// handleExecutionError maps runner.ExecutionError types to HTTP status codes and writes the response.
// If the error includes function output, it will be included in the response.
func handleExecutionError(w http.ResponseWriter, err error, functionName string) {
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
				RespondJSON(w, statusCode, jsonOutput)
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

// Login handles user authentication by executing the "login" function and issuing JWT tokens
// POST /api/auth/login
func Login(db *database.DB, cfg *config.Config, jwtMgr *jwtmanager.JWTManager) http.HandlerFunc {
	functionRunner := runner.NewFunctionRunner(db, cfg, nil) // No internal key manager for login

	return func(w http.ResponseWriter, r *http.Request) {
		// Check if JWT manager is available
		if jwtMgr == nil {
			log.Printf("JWT manager is not configured (JWT_SECRET not set)")
			utils.RespondError(w, http.StatusServiceUnavailable, "JWT authentication is not configured")
			return
		}

		// Parse request body
		requestDataMap, err := parseAuthRequest(r)
		if err != nil {
			utils.RespondError(w, http.StatusBadRequest, "failed to read request body")
			return
		}

		// Prepare request data for function execution
		requestData := map[string]interface{}{
			"data": requestDataMap,
		}

		// Execute login function
		ctx := r.Context()
		result, err := functionRunner.Run(ctx, "login", requestData)
		if err != nil {
			handleExecutionError(w, err, "login")
			return
		}

		// Parse login function response - first check if it's valid JSON
		var rawResponse map[string]interface{}
		if err := json.Unmarshal([]byte(result.Output), &rawResponse); err != nil {
			log.Printf("Failed to parse login function response as JSON: %v", err)
			log.Printf("Login function output: %s", result.Output)
			utils.RespondError(w, http.StatusInternalServerError, "login function returned invalid JSON response")
			return
		}

		// Check if 'login' field exists
		loginValue, hasLoginField := rawResponse["login"]
		if !hasLoginField {
			log.Printf("Login function returned invalid response: missing 'login' field")
			log.Printf("Login function output: %s", result.Output)
			utils.RespondError(w, http.StatusInternalServerError, "login function returned invalid response: missing required 'login' field")
			return
		}

		// Parse into structured response for easier access
		var loginResp LoginFunctionResponse
		if err := json.Unmarshal([]byte(result.Output), &loginResp); err != nil {
			// This shouldn't happen since we already validated JSON, but handle it anyway
			log.Printf("Failed to parse login function response into struct: %v", err)
			log.Printf("Login function output: %s", result.Output)
			utils.RespondError(w, http.StatusInternalServerError, "login function returned invalid response format")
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
			utils.RespondError(w, http.StatusInternalServerError, fmt.Sprintf("login function returned invalid 'login' value: %q (expected 'success' or 'failure')", loginValue))
			return
		}

		// Validate user_id is present
		if loginResp.UserID == "" {
			log.Printf("Login function returned success but missing user_id")
			utils.RespondError(w, http.StatusInternalServerError, "login function returned invalid response: missing user_id")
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
			Token: token,
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := json.NewEncoder(w).Encode(response); err != nil {
			log.Printf("Failed to encode login response: %v", err)
		}
	}
}

// SignUp handles user registration by executing the "sign-up" function
// POST /api/auth/sign-up
func SignUp(db *database.DB, cfg *config.Config) http.HandlerFunc {
	functionRunner := runner.NewFunctionRunner(db, cfg, nil) // No internal key manager for sign-up

	return func(w http.ResponseWriter, r *http.Request) {
		// Parse request body
		requestDataMap, err := parseAuthRequest(r)
		if err != nil {
			utils.RespondError(w, http.StatusBadRequest, "failed to read request body")
			return
		}

		// Prepare request data for function execution
		requestData := map[string]interface{}{
			"data": requestDataMap,
		}

		// Execute sign-up function
		ctx := r.Context()
		result, err := functionRunner.Run(ctx, "sign-up", requestData)
		if err != nil {
			handleExecutionError(w, err, "sign-up")
			return
		}

		// Validate that output is valid JSON
		var jsonOutput interface{}
		if err := json.Unmarshal([]byte(result.Output), &jsonOutput); err != nil {
			log.Printf("Failed to parse sign-up function response as JSON: %v", err)
			log.Printf("Sign-up function output: %s", result.Output)
			utils.RespondError(w, http.StatusInternalServerError, "sign-up function returned invalid JSON output")
			return
		}

		// Return function output as-is (no format restrictions)
		RespondJSON(w, http.StatusOK, jsonOutput)
	}
}

