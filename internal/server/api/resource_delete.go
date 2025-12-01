package api

import (
	"context"
	"log"
	"net/http"
	"time"

	"trezo-funk/internal/database"
	"trezo-funk/internal/server/service/deleter"
	"trezo-funk/internal/server/service/processmanager"
	"trezo-funk/internal/utils"

	"github.com/go-chi/chi/v5"
)

// ResourceDelete handles DELETE /api/resource/{name}/delete requests for removing functions and processes.
// It automatically stops running processes before deletion to prevent orphaned processes.
// It deletes the function record, associated environment variables (via CASCADE),
// and all cached binary and JSON files from the filesystem.
//
// The endpoint is idempotent: deleting a non-existent resource returns 200 OK with no body.
// Process stop errors are logged but don't fail the request (best-effort cleanup).
// Filesystem cleanup errors are logged but don't fail the request.
func ResourceDelete(db *database.DB, processManagementSvc *processmanager.ProcessManagementService) http.HandlerFunc {
	// Create deletion service with process management if available
	var service *deleter.DeletionService
	if processManagementSvc != nil {
		// db implements both FunctionDeleter and ProcessChecker (via ProcessManager interface)
		service = deleter.NewWithProcessManagement(db, processManagementSvc, db)
	} else {
		// Fallback to basic deletion service if process management is not available
		service = deleter.New(db)
	}

	return func(w http.ResponseWriter, r *http.Request) {
		// Extract resource name from URL path
		resourceName := chi.URLParam(r, "name")
		if resourceName == "" {
			utils.RespondError(w, http.StatusBadRequest, "resource name is required")
			return
		}

		// Create context with timeout
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		// Delegate to deletion service (will stop process if running)
		_, err := service.Delete(ctx, resourceName)
		if err != nil {
			// Handle deletion errors
			if delErr, ok := err.(*deleter.DeletionError); ok {
				HandleDeletionError(w, delErr)
			} else {
				log.Printf("Unexpected deletion error: %v", err)
				utils.RespondError(w, http.StatusInternalServerError, "internal server error")
			}
			return
		}

		// Return 200 OK with no body (idempotent - success whether resource existed or not)
		w.WriteHeader(http.StatusOK)
	}
}

