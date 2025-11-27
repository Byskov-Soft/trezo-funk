package database

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"trezo-funk/internal/config"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrConnection = errors.New("connection error")
	ErrSchema     = errors.New("schema error")
)

// DBPool defines the interface for database pool operations.
// This interface enables unit testing of DB methods with mocks by abstracting
// the pool implementation. The concrete *pgxpool.Pool automatically implements
// this interface, ensuring backward compatibility.
type DBPool interface {
	Begin(ctx context.Context) (pgx.Tx, error)
	QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row
	Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error)
	Exec(ctx context.Context, sql string, args ...interface{}) (pgconn.CommandTag, error)
	Ping(ctx context.Context) error
	Close()
}

// DB wraps the pgx connection pool
type DB struct {
	Pool DBPool
}

// New creates a new database connection pool with retry logic
func New(ctx context.Context, cfg config.DatabaseConfig) (*DB, error) {
	connString := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Database,
	)

	poolConfig, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database config: %w", err)
	}

	// Configure connection pool
	poolConfig.MaxConns = int32(cfg.MaxConns)
	poolConfig.MinConns = int32(cfg.MinConns)
	poolConfig.MaxConnIdleTime = cfg.MaxIdleTime
	poolConfig.HealthCheckPeriod = 1 * time.Minute

	// Retry logic with exponential backoff
	maxRetries := 5
	var pool *pgxpool.Pool

	for i := 0; i < maxRetries; i++ {
		pool, err = pgxpool.NewWithConfig(ctx, poolConfig)
		if err == nil {
			// Test the connection
			if err = pool.Ping(ctx); err == nil {
				log.Printf("Successfully connected to database at %s:%d", cfg.Host, cfg.Port)
				return &DB{Pool: pool}, nil
			}
			pool.Close()
		}

		// Calculate backoff delay
		delay := time.Duration(1<<uint(i)) * time.Second
		if i < maxRetries-1 {
			log.Printf("Failed to connect to database (attempt %d/%d): %v. Retrying in %v...",
				i+1, maxRetries, err, delay)
			time.Sleep(delay)
		}
	}

	return nil, fmt.Errorf("%w: failed to connect to database after %d attempts: %v", ErrConnection, maxRetries, err)
}

// Close gracefully closes the database connection pool
func (db *DB) Close() {
	if db.Pool != nil {
		log.Println("Closing database connection pool...")
		db.Pool.Close()
	}
}

// Creates a new database connection and initialize schema creation
func ConnectAndInitializeSchema(ctx context.Context, cfg config.DatabaseConfig) (*DB, error) {
	// First establish connection
	db, err := New(ctx, cfg)
	if err != nil {
		return nil, err
	}

	// Then initialize schema
	if err = InitializeSchema(ctx, db); err != nil {
		db.Close()
		return nil, fmt.Errorf("%w: failed to initialize database schema: %v", ErrSchema, err)
	}

	return db, nil
}

// Ping checks if the database connection is alive
func (db *DB) Ping(ctx context.Context) error {
	return db.Pool.Ping(ctx)
}
