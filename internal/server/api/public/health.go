package public

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"trezo-funk/internal/database"
)

// Health is the health check endpoint handler
func Health(db *database.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		// Check database connectivity
		dbStatus := "connected"
		if err := db.Ping(ctx); err != nil {
			dbStatus = "disconnected"
			log.Printf("Database health check failed: %v", err)
		}

		response := map[string]string{
			"status":   "healthy",
			"database": dbStatus,
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := json.NewEncoder(w).Encode(response); err != nil {
			log.Printf("Failed to encode health response: %v", err)
		}
	}
}

