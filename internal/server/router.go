package server

import (
	"trezo-funk/internal/server/api"

	"github.com/go-chi/chi/v5"
)

// RegisterRoutes sets up all HTTP routes for the server
func RegisterRoutes(router *chi.Mux, s *Server) {
	router.Get("/health", api.Health(s.db))
	router.Get("/api/test", api.Test())
	router.Post("/api/deploy", api.Deploy(s.db))
	router.Post("/api/funk/{function-name}", api.Funk(s.db))
}
