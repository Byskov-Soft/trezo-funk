package server

import (
	"trezo-funk/internal/server/handlers"

	"github.com/go-chi/chi/v5"
)

// RegisterRoutes sets up all HTTP routes for the server
func RegisterRoutes(router *chi.Mux, s *Server) {
	router.Get("/health", handlers.Health(s.db))
	router.Get("/api/test", handlers.Test())
}
