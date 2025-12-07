package api

import (
	"encoding/json"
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

		// Limit request size
		r.Body = http.MaxBytesReader(w, r.Body, 100*1024*1024) // 100 MB

		// Read and parse request body
		requestBody, err := io.ReadAll(r.Body)
		if err != nil {
			log.Printf("Failed to read request body: %v", err)
			utils.RespondError(w, http.StatusBadRequest, "failed to read request body")
			return
		}

		// Parse JSON request body
		var loginReq LoginRequest
		if err := json.Unmarshal(requestBody, &loginReq); err != nil {
			log.Printf("Failed to parse request body as JSON: %v", err)
			utils.RespondError(w, http.StatusBadRequest, "request body must be valid JSON")
			return
		}

		// Prepare request data for function execution
		requestData := map[string]interface{}{
			"data": loginReq.Data,
		}

		// Execute login function
		ctx := r.Context()
		result, err := functionRunner.Run(ctx, "login", requestData)
		if err != nil {
			// Handle different types of execution errors
			if execErr, ok := err.(*runner.ExecutionError); ok {
				switch execErr.Type {
				case "NotFound":
					log.Printf("Login function not found: %v", execErr)
					utils.RespondError(w, http.StatusNotFound, "login function not deployed")
				case "Validation":
					log.Printf("Login function validation error: %v", execErr)
					utils.RespondError(w, http.StatusBadRequest, execErr.Message)
				case "Timeout":
					log.Printf("Login function execution timeout: %v", execErr)
					utils.RespondError(w, http.StatusRequestTimeout, "login request timed out")
				default:
					log.Printf("Login function execution error: %v", execErr)
					utils.RespondError(w, http.StatusInternalServerError, "login function execution failed")
				}
			} else {
				log.Printf("Unexpected error during login function execution: %v", err)
				utils.RespondError(w, http.StatusInternalServerError, "internal server error")
			}
			return
		}

		// Parse login function response
		var loginResp LoginFunctionResponse
		if err := json.Unmarshal([]byte(result.Output), &loginResp); err != nil {
			log.Printf("Failed to parse login function response as JSON: %v", err)
			log.Printf("Login function output: %s", result.Output)
			utils.RespondError(w, http.StatusInternalServerError, "login function returned invalid response")
			return
		}

		// Check login status
		if loginResp.Login != "success" {
			// Login failed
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

