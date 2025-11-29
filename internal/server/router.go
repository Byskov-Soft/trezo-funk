package server

import (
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
		r.Post("/api/deploy", api.Deploy(s.db))
		r.Post("/api/funk/{function-name}", api.Funk(s.db))
		r.Delete("/api/funk/{function-name}", api.Delete(s.db))
	})
}
