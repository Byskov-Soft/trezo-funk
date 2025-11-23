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
)

func main() {
	// Load configuration
	cfg, err := config.Load()

	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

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

	// Create and start HTTP server
	srv := server.New(cfg.Server, db)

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

	// Graceful shutdown with timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
