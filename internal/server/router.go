package server

import (
	"net/http"

	"trezo-funk/internal/server/api"
	"trezo-funk/internal/server/middleware"

	"github.com/go-chi/chi/v5"
)

// RegisterRoutes sets up all HTTP routes for the server
func RegisterRoutes(router *chi.Mux, s *Server) {
	// Apply CORS middleware globally (before authentication)
	router.Use(middleware.CORS(s.cfg))

	// Public routes (no authentication required)
	router.Get("/health", api.Health(s.db))

		// Protected routes (require authentication)
		router.Group(func(r chi.Router) {
			r.Use(middleware.RequireAPIKey(s.cfg))
			
			r.Get("/api/test", api.Test())
			// Use closure to access processManager and processRunner at request time
			r.Post("/api/deploy", func(w http.ResponseWriter, r *http.Request) {
				api.Deploy(s.db, s.processManager, s.processRunner)(w, r)
			})
			r.Post("/api/funk/{function-name}", api.Funk(s.db, s.cfg))
			r.Delete("/api/funk/{function-name}", api.Delete(s.db))
		})
}
