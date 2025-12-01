package server

import (
	"encoding/json"
	"net/http"

	"trezo-funk/internal/server/api"
	"trezo-funk/internal/server/api/process"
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
			
			// Resource deletion endpoint (unified endpoint for functions and processes)
			r.Delete("/api/resource/{name}/delete", func(w http.ResponseWriter, r *http.Request) {
				if s.processManagementSvc == nil {
					// Fallback to basic deletion if process management is not available
					api.ResourceDelete(s.db, nil)(w, r)
				} else {
					api.ResourceDelete(s.db, s.processManagementSvc)(w, r)
				}
			})
			
			// Process management endpoints (use closures to access service at request time)
			r.Post("/api/process/{function-name}/start", func(w http.ResponseWriter, r *http.Request) {
				if s.processManagementSvc == nil {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusServiceUnavailable)
					json.NewEncoder(w).Encode(map[string]string{"error": "process management service not available"})
					return
				}
				process.ProcessStart(s.processManagementSvc)(w, r)
			})
			r.Post("/api/process/{function-name}/stop", func(w http.ResponseWriter, r *http.Request) {
				if s.processManagementSvc == nil {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusServiceUnavailable)
					json.NewEncoder(w).Encode(map[string]string{"error": "process management service not available"})
					return
				}
				process.ProcessStop(s.processManagementSvc)(w, r)
			})
			r.Post("/api/process/{function-name}/disable", func(w http.ResponseWriter, r *http.Request) {
				if s.processManagementSvc == nil {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusServiceUnavailable)
					json.NewEncoder(w).Encode(map[string]string{"error": "process management service not available"})
					return
				}
				process.ProcessDisable(s.processManagementSvc)(w, r)
			})
			r.Post("/api/process/{function-name}/enable", func(w http.ResponseWriter, r *http.Request) {
				if s.processManagementSvc == nil {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusServiceUnavailable)
					json.NewEncoder(w).Encode(map[string]string{"error": "process management service not available"})
					return
				}
				process.ProcessEnable(s.processManagementSvc)(w, r)
			})
			r.Get("/api/status", func(w http.ResponseWriter, r *http.Request) {
				if s.processManagementSvc == nil {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusServiceUnavailable)
					json.NewEncoder(w).Encode(map[string]string{"error": "process management service not available"})
					return
				}
				api.Status(s.processManagementSvc)(w, r)
			})
		})
}
