package server

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"trezo-funk/internal/config"
	"trezo-funk/internal/database"
	"trezo-funk/internal/server/service/bouncemanager"
	"trezo-funk/internal/server/service/deployer"
	"trezo-funk/internal/server/service/internalkeymanager"
	"trezo-funk/internal/server/service/jwtmanager"
	"trezo-funk/internal/server/service/processmanager"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// Server represents the HTTP server
type Server struct {
	router                *chi.Mux
	server                *http.Server
	db                    *database.DB
	cfg                   *config.Config
	processManager        deployer.ProcessManager
	processRunner         deployer.ProcessRunner
	processManagementSvc  *processmanager.ProcessManagementService
	internalKeyManager    *internalkeymanager.InternalKeyManager
	jwtManager            *jwtmanager.JWTManager
}

// New creates a new HTTP server with Chi router
func New(cfg *config.Config, db *database.DB) *Server {
	s := &Server{
		router: chi.NewRouter(),
		db:     db,
		cfg:    cfg,
	}

	// Initialize BounceManager singleton
	bouncemanager.CreateBounceManager()

	// Configure middleware
	s.router.Use(middleware.RequestID)
	s.router.Use(middleware.RealIP)
	// Logger middleware that skips /health requests
	s.router.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/health" {
				middleware.Logger(next).ServeHTTP(w, r)
			} else {
				next.ServeHTTP(w, r)
			}
		})
	})
	s.router.Use(middleware.Recoverer)

	// Register routes
	RegisterRoutes(s.router, s)

	// Create HTTP server
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	s.server = &http.Server{
		Addr:         addr,
		Handler:      s.router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	// Log warning if authentication is disabled
	if cfg.Auth.DisableAuth {
		log.Println("WARNING: Authentication is disabled (DISABLE_AUTH=true). This should only be used for testing.")
	}

	return s
}

// DB returns the database connection
func (s *Server) DB() *database.DB {
	return s.db
}

// SetProcessServices sets the process manager and runner for long-running process support.
func (s *Server) SetProcessServices(processManager deployer.ProcessManager, processRunner deployer.ProcessRunner) {
	s.processManager = processManager
	s.processRunner = processRunner
	
	// Create process management service
	// s.db implements database.ProcessManager, so we can use it directly
	if processRunner != nil {
		s.processManagementSvc = processmanager.New(s.db, processRunner)
		log.Printf("Process management service created")
	}
	
	log.Printf("Process services configured: processManager=%v, processRunner=%v", processManager != nil, processRunner != nil)
}

// SetInternalKeyManager sets the internal key manager for function execution.
func (s *Server) SetInternalKeyManager(ikm *internalkeymanager.InternalKeyManager) {
	s.internalKeyManager = ikm
	log.Printf("Internal key manager configured")
}

// InternalKeyManager returns the internal key manager.
func (s *Server) InternalKeyManager() *internalkeymanager.InternalKeyManager {
	return s.internalKeyManager
}

// SetJWTManager sets the JWT manager for authentication.
func (s *Server) SetJWTManager(jm *jwtmanager.JWTManager) {
	s.jwtManager = jm
	if jm != nil {
		log.Printf("JWT manager configured")
	}
}

// JWTManager returns the JWT manager.
func (s *Server) JWTManager() *jwtmanager.JWTManager {
	return s.jwtManager
}

// Start begins listening for HTTP requests
func (s *Server) Start() error {
	log.Printf("Starting HTTP server on %s", s.server.Addr)
	logRoutes(s.router)
	if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("server failed to start: %w", err)
	}
	return nil
}

// Shutdown gracefully shuts down the HTTP server
func (s *Server) Shutdown(ctx context.Context) error {
	log.Println("Shutting down HTTP server...")
	return s.server.Shutdown(ctx)
}
