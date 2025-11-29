package api

import (
	"context"
	"log"
	"net/http"
	"time"

	"trezo-funk/internal/database"
	"trezo-funk/internal/server/service/deleter"

	"github.com/go-chi/chi/v5"
)

// Delete handles DELETE /api/funk/{function-name} requests for removing deployed functions.
// It deletes the function record, associated environment variables (via CASCADE),
// and all cached binary and JSON files from the filesystem.
//
// The endpoint is idempotent: deleting a non-existent function returns 200 OK with no body.
// Filesystem cleanup errors are logged but don't fail the request.
func Delete(db *database.DB) http.HandlerFunc {
	service := deleter.New(db)

	return func(w http.ResponseWriter, r *http.Request) {
		// Extract function name from URL path
		functionName := chi.URLParam(r, "function-name")
		if functionName == "" {
			respondError(w, http.StatusBadRequest, "function name is required")
			return
		}

		// Create context with timeout
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		// Delegate to deletion service
		_, err := service.Delete(ctx, functionName)
		if err != nil {
			// Handle deletion errors
			if delErr, ok := err.(*deleter.DeletionError); ok {
				handleDeletionError(w, delErr)
			} else {
				log.Printf("Unexpected deletion error: %v", err)
				respondError(w, http.StatusInternalServerError, "internal server error")
			}
			return
		}

		// Return 200 OK with no body (idempotent - success whether function existed or not)
		w.WriteHeader(http.StatusOK)
	}
}

// handleDeletionError maps deletion service errors to HTTP responses.
func handleDeletionError(w http.ResponseWriter, err *deleter.DeletionError) {
	var statusCode int
	switch err.Type {
	case "Database":
		statusCode = http.StatusInternalServerError
		log.Printf("Deletion database error: %v", err)
	default:
		statusCode = http.StatusInternalServerError
		log.Printf("Unknown deletion error: %v", err)
	}

	respondError(w, statusCode, err.Message)
}

