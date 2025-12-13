package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"trezo-funk/internal/config"
	"trezo-funk/internal/database"
	"trezo-funk/internal/server"
	"trezo-funk/internal/server/service/internalkeymanager"
	"trezo-funk/internal/server/service/jwtmanager"
	"trezo-funk/internal/server/service/processrunner"
	"trezo-funk/internal/server/service/scheduler"
	"trezo-funk/internal/utils"
)

func main() {
	// Load configuration
	cfg, err := config.Load()

	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize logger with configured log level
	utils.InitLogger(cfg.Server.LogLevel)

	// Initialize database connection and schema
	ctx := context.Background()
	db, err := database.ConnectAndInitializeSchema(ctx, cfg.Database)

	if err != nil {
		// Check if it's a connection or schema error
		if errors.Is(err, database.ErrConnection) {
			log.Fatalf("Database connection failed: %v", err)
		} else if errors.Is(err, database.ErrSchema) {
			log.Fatalf("Database schema initialization failed: %v", err)
		} else {
			log.Fatalf("Database initialization failed: %v", err)
		}
	}

	defer db.Close()

	// Create internal key manager
	internalKeyManager := internalkeymanager.New()

	// Create JWT manager if JWT_SECRET is configured
	var jwtMgr *jwtmanager.JWTManager
	if cfg.Auth.JWT.Secret != "" {
		jwtMgr = jwtmanager.NewJWTManager(cfg.Auth.JWT.Secret, cfg.Auth.JWT.Expiration)
		log.Printf("JWT manager initialized (expiration: %v)", cfg.Auth.JWT.Expiration)
	} else {
		log.Printf("JWT_SECRET not configured, JWT authentication disabled")
	}

	// Create process runner and scheduler
	processRunner := processrunner.New(db, internalKeyManager, cfg)
	processScheduler := scheduler.New(db, processRunner, cfg)

	// Create and start HTTP server
	srv := server.New(cfg, db)
	srv.SetProcessServices(db, processRunner)
	srv.SetInternalKeyManager(internalKeyManager)
	srv.SetJWTManager(jwtMgr)

	// Create context for scheduler (will be cancelled on shutdown)
	schedulerCtx, cancelScheduler := context.WithCancel(context.Background())
	defer cancelScheduler()

	// Start scheduler in background
	if err := processScheduler.Start(schedulerCtx); err != nil {
		log.Fatalf("Failed to start process scheduler: %v", err)
	}

	// Start server in a goroutine
	go func() {
		if err := srv.Start(); err != nil {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutdown signal received")

	// Cancel scheduler context (scheduler will stop)
	cancelScheduler()

	// Wait a bit for scheduler to stop
	time.Sleep(1 * time.Second)

	// Graceful shutdown with timeout
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelShutdown()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
