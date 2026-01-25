package user

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"trezo-funk/internal/config"
	"trezo-funk/internal/database"
	"trezo-funk/internal/server/api/common"
	"trezo-funk/internal/server/api/user/shared"
	"trezo-funk/internal/server/service/internalkeymanager"
	"trezo-funk/internal/server/service/jwtmanager"
	"trezo-funk/internal/server/service/runner"
	"trezo-funk/internal/utils"
)

var (
	uploadsDir = "/uploads"
)

// Upload handles file uploads and executes handler functions
// POST /api/upload
func Upload(db *database.DB, cfg *config.Config, ikm *internalkeymanager.InternalKeyManager, jwtMgr *jwtmanager.JWTManager) http.HandlerFunc {
	functionRunner := runner.NewFunctionRunner(db, cfg, ikm)

	return func(w http.ResponseWriter, r *http.Request) {
		// Limit request size
		shared.LimitRequestSize(r, shared.MaxRequestSize)

		// Validate JWT authentication (user JWT, not API key)
		var userID string // Will be populated from JWT claims
		if !cfg.Auth.DisableAuth {
			if jwtMgr == nil {
				log.Printf("Upload endpoint called but JWT manager is not configured")
				utils.RespondError(w, http.StatusServiceUnavailable, "JWT authentication is not configured")
				return
			}

			// Get Authorization header
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				log.Printf("Upload endpoint called without Authorization header")
				utils.RespondError(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			// Check Bearer prefix (case-sensitive)
			if !strings.HasPrefix(authHeader, "Bearer ") {
				log.Printf("Upload endpoint called with invalid Authorization header format")
				utils.RespondError(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			// Extract token
			token := strings.TrimPrefix(authHeader, "Bearer ")

			// Check if token is JWT format (three dot-separated parts)
			if !isJWTFormat(token) {
				log.Printf("Upload endpoint called with non-JWT token (JWT required)")
				utils.RespondError(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			// Validate JWT token
			claims, err := jwtMgr.ValidateToken(token)
			if err != nil {
				log.Printf("Upload endpoint called with invalid JWT token: %v", err)
				utils.RespondError(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			// Extract user ID from JWT claims
			userID = claims.UserID
			if userID == "" {
				log.Printf("Upload endpoint called with JWT containing empty user ID")
				utils.RespondError(w, http.StatusUnauthorized, "invalid user ID in token")
				return
			}
		}

		// Parse multipart form
		if err := r.ParseMultipartForm(shared.MaxRequestSize); err != nil {
			log.Printf("Failed to parse multipart form: %v", err)
			utils.RespondError(w, http.StatusBadRequest, "failed to parse multipart form")
			return
		}

		// Extract handler function name
		handlerName := r.FormValue("handler")
		if handlerName == "" {
			utils.RespondError(w, http.StatusBadRequest, "handler field is required")
			return
		}

		// Validate handler function exists and has META_TYPE=upload-handler
		ctx := r.Context()
		// Special case: upload handler not found should return 400, not 404
		metadata, err := db.GetFunctionMetadata(ctx, handlerName)
		if err != nil {
			if err.Error() == "function not found: "+handlerName {
				utils.RespondError(w, http.StatusBadRequest, "handler function not found: "+handlerName)
				return
			}
			log.Printf("Failed to retrieve function metadata: %v", err)
			utils.RespondError(w, http.StatusInternalServerError, "internal server error")
			return
		}

		envVars, err := db.GetFunctionEnvVars(ctx, metadata.ID)
		if err != nil {
			log.Printf("Failed to retrieve function environment variables: %v", err)
			utils.RespondError(w, http.StatusInternalServerError, "internal server error")
			return
		}

		funcData := &shared.FunctionMetadataAndEnvVars{
			Metadata: metadata,
			EnvVars:  envVars,
		}

		// Validate handler function has META_TYPE=upload-handler
		metaType, exists := funcData.EnvVars["META_TYPE"]
		if !exists || metaType != "upload-handler" {
			utils.RespondError(w, http.StatusBadRequest, fmt.Sprintf("handler function '%s' must have META_TYPE=upload-handler", handlerName))
			return
		}

		// Read META_RUN_METHOD from function metadata (default to "sync" if not provided)
		runMethod := funcData.EnvVars["META_RUN_METHOD"]
		if runMethod == "" {
			runMethod = "sync"
		}
		if runMethod != "sync" && runMethod != "async" {
			utils.RespondError(w, http.StatusBadRequest, "META_RUN_METHOD must be 'sync' or 'async'")
			return
		}

		// Check bounce before handler execution
		if shared.CheckBounce(w, funcData.EnvVars) {
			return
		}

		// Get file from form
		file, fileHeader, err := r.FormFile("file")
		if err != nil {
			log.Printf("Failed to get file from form: %v", err)
			utils.RespondError(w, http.StatusBadRequest, "file field is required")
			return
		}
		defer file.Close()

		// Ensure uploads directory exists
		if err := os.MkdirAll(uploadsDir, 0755); err != nil {
			log.Printf("Failed to create uploads directory: %v", err)
			utils.RespondError(w, http.StatusInternalServerError, "failed to create uploads directory")
			return
		}

		// Save file to uploads directory with original filename
		filename := fileHeader.Filename
		filePath := filepath.Join(uploadsDir, filename)
		
		// Create destination file
		dst, err := os.Create(filePath)
		if err != nil {
			log.Printf("Failed to create destination file: %v", err)
			utils.RespondError(w, http.StatusInternalServerError, "failed to save file")
			return
		}
		defer dst.Close()

		// Copy file content
		if _, err := io.Copy(dst, file); err != nil {
			log.Printf("Failed to copy file content: %v", err)
			// Clean up partial file
			os.Remove(filePath)
			utils.RespondError(w, http.StatusInternalServerError, "failed to save file")
			return
		}

		// Execute handler function based on RUN_METHOD
		// Pass uploaded file path directly as command-line argument (not wrapped in JSON)
		if runMethod == "async" {
			// Execute in background goroutine
			go func() {
				_, err := functionRunner.RunWithFilePath(context.Background(), handlerName, filePath, userID)
				// Update bounce manager after execution (regardless of success or failure)
				shared.UpdateBounce(funcData.EnvVars)
				if err != nil {
					log.Printf("Async handler execution failed for '%s': %v", handlerName, err)
				}
			}()

			// Return success response immediately
			common.RespondJSON(w, http.StatusOK, map[string]string{"status": "success"})
			return
		}

		// Sync mode: wait for handler execution
		result, err := functionRunner.RunWithFilePath(ctx, handlerName, filePath, userID)
		
		// Update bounce manager after execution (regardless of success or failure)
		shared.UpdateBounce(funcData.EnvVars)
		
		if err != nil {
			shared.HandleExecutionError(w, err, handlerName)
			return
		}

		// Return handler function output (same format as funk endpoint)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(result.Output)); err != nil {
			log.Printf("Failed to write response: %v", err)
		}
	}
}

