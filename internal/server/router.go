package server

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"trezo-funk/internal/server/api/admin"
	"trezo-funk/internal/server/api/public"
	"trezo-funk/internal/server/api/user"
	"trezo-funk/internal/server/middleware"
	"trezo-funk/internal/server/service/filestore"

	"github.com/go-chi/chi/v5"
)

// RegisterRoutes sets up all HTTP routes for the server
func RegisterRoutes(router *chi.Mux, s *Server) {
	// Apply CORS middleware globally (before authentication)
	router.Use(middleware.CORS(s.cfg))

	// Public routes (no authentication required)
	router.Get("/health", public.Health(s.db))

	// Auth login route (public, no authentication required)
	router.Post("/api/auth/login", func(w http.ResponseWriter, r *http.Request) {
		user.Login(s.db, s.cfg, s.internalKeyManager, s.jwtManager)(w, r)
	})

	// Auth sign-up route (public, no authentication required)
	router.Post("/api/auth/sign-up", func(w http.ResponseWriter, r *http.Request) {
		user.SignUp(s.db, s.cfg, s.internalKeyManager)(w, r)
	})

	// Block direct access to login function via /api/funk/auth-login
	router.Post("/api/funk/auth-login", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		if _, err := w.Write([]byte(`{"error": "not found"}`)); err != nil {
			log.Printf("Failed to write response: %v", err)
		}
	})

	// Block direct access to sign-up function via /api/funk/auth-sign-up
	router.Post("/api/funk/auth-sign-up", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		if _, err := w.Write([]byte(`{"error": "not found"}`)); err != nil {
			log.Printf("Failed to write response: %v", err)
		}
	})

	// Funk route (handles authentication internally based on function type)
	// Use closure to access internalKeyManager, jwtManager, and config at request time
	router.Post("/api/funk/{function-name}", func(w http.ResponseWriter, r *http.Request) {
		user.Funk(s.db, s.cfg, s.internalKeyManager, s.jwtManager)(w, r)
	})

	// Upload route (requires JWT authentication, handled in handler)
	// Use closure to access jwtManager and config at request time
	fileStore := filestore.New(s.db, s.cfg)

	router.Post("/api/upload", func(w http.ResponseWriter, r *http.Request) {
		user.Upload(s.db, s.cfg, s.internalKeyManager, s.jwtManager, fileStore)(w, r)
	})

	router.Post("/api/files", func(w http.ResponseWriter, r *http.Request) {
		user.Files(s.cfg, s.internalKeyManager, fileStore)(w, r)
	})

	router.Get("/api/download/list", func(w http.ResponseWriter, r *http.Request) {
		user.DownloadList(s.db, s.cfg, s.jwtManager)(w, r)
	})

	router.Get("/api/download/{id}", func(w http.ResponseWriter, r *http.Request) {
		user.Download(s.db, s.cfg, s.jwtManager)(w, r)
	})

	// Protected routes (require authentication)
	router.Group(func(r chi.Router) {
		r.Use(middleware.RequireAPIKey(s.cfg))

		// Use closure to access processManager and processRunner at request time
		r.Post("/api/deploy", func(w http.ResponseWriter, r *http.Request) {
			admin.Deploy(s.db, s.processManager, s.processRunner)(w, r)
		})

		// Resource deletion endpoint (unified endpoint for functions and processes)
		r.Delete("/api/resource/{name}/delete", func(w http.ResponseWriter, r *http.Request) {
			if s.processManagementSvc == nil {
				// Fallback to basic deletion if process management is not available
				admin.ResourceDelete(s.db, nil)(w, r)
			} else {
				admin.ResourceDelete(s.db, s.processManagementSvc)(w, r)
			}
		})

		// Process management endpoints (use closures to access service at request time)
		r.Post("/api/process/{function-name}/start", func(w http.ResponseWriter, r *http.Request) {
			if s.processManagementSvc == nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusServiceUnavailable)
				if err := json.NewEncoder(w).Encode(map[string]string{"error": "process management service not available"}); err != nil {
					log.Printf("Failed to encode error response: %v", err)
				}
				return
			}
			admin.ProcessStart(s.processManagementSvc)(w, r)
		})
		r.Post("/api/process/{function-name}/stop", func(w http.ResponseWriter, r *http.Request) {
			if s.processManagementSvc == nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusServiceUnavailable)
				if err := json.NewEncoder(w).Encode(map[string]string{"error": "process management service not available"}); err != nil {
					log.Printf("Failed to encode error response: %v", err)
				}
				return
			}
			admin.ProcessStop(s.processManagementSvc)(w, r)
		})
		r.Post("/api/process/{function-name}/disable", func(w http.ResponseWriter, r *http.Request) {
			if s.processManagementSvc == nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusServiceUnavailable)
				if err := json.NewEncoder(w).Encode(map[string]string{"error": "process management service not available"}); err != nil {
					log.Printf("Failed to encode error response: %v", err)
				}
				return
			}
			admin.ProcessDisable(s.processManagementSvc)(w, r)
		})
		r.Post("/api/process/{function-name}/enable", func(w http.ResponseWriter, r *http.Request) {
			if s.processManagementSvc == nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusServiceUnavailable)
				if err := json.NewEncoder(w).Encode(map[string]string{"error": "process management service not available"}); err != nil {
					log.Printf("Failed to encode error response: %v", err)
				}
				return
			}
			admin.ProcessEnable(s.processManagementSvc)(w, r)
		})
		r.Get("/api/status", func(w http.ResponseWriter, r *http.Request) {
			if s.processManagementSvc == nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusServiceUnavailable)
				if err := json.NewEncoder(w).Encode(map[string]string{"error": "process management service not available"}); err != nil {
					log.Printf("Failed to encode error response: %v", err)
				}
				return
			}
			admin.Status(s.processManagementSvc)(w, r)
		})
	})
}

func listRoutes(router chi.Routes) []string {
	routes := []string{}
	_ = chi.Walk(router, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		switch method {
		case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
			routes = append(routes, method+" "+strings.TrimSuffix(route, "/"))
		}
		return nil
	})
	return routes
}

func logRoutes(router chi.Routes) {
	log.Printf("Available endpoints:\n  %s", strings.Join(listRoutes(router), "\n  "))
}
