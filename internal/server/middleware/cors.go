package middleware

import (
	"net/http"
	"trezo-funk/internal/config"

	"github.com/go-chi/cors"
)

// CORS creates CORS middleware with configuration from config
func CORS(cfg *config.Config) func(http.Handler) http.Handler {
	return cors.Handler(cors.Options{
		AllowedOrigins:   cfg.Auth.CORSAllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "DELETE", "OPTIONS"},
		// Note: INTERNAL_KEY header is for server-to-server calls (functions calling functions),
		// so it doesn't need to be in AllowedHeaders for CORS. CORS only applies to browser requests.
		// Functions make server-to-server calls without Origin headers, so CORS doesn't apply.
		AllowedHeaders:   []string{"Authorization", "Content-Type"},
		ExposedHeaders:   []string{},
		AllowCredentials: false,
		MaxAge:           300, // 5 minutes
	})
}

