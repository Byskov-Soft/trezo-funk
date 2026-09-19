package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all application configuration
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Auth     AuthConfig
}

// AuthConfig holds authentication and CORS configuration
type AuthConfig struct {
	APIKey             string
	DisableAuth        bool
	CORSAllowedOrigins []string
	JWT                JWTConfig
}

// JWTConfig holds JWT authentication configuration
type JWTConfig struct {
	Secret     string
	Expiration time.Duration
}

// ServerConfig holds HTTP server configuration
type ServerConfig struct {
	Host                     string
	Port                     int
	ReadTimeout              time.Duration
	WriteTimeout             time.Duration
	IdleTimeout              time.Duration
	MaxProcessTry            int
	FunctionExecutionTimeout time.Duration
	LogLevel                 string
	FilesDir                 string
	UserUploadMB             int
	UploadGraceMB            int
}

// DatabaseConfig holds PostgreSQL connection configuration
type DatabaseConfig struct {
	Host        string
	Port        int
	User        string
	Password    string
	Database    string
	MaxConns    int
	MinConns    int
	MaxIdleTime time.Duration
}

// Load reads configuration from environment variables
// In development, it first loads .env file using godotenv
func Load() (*Config, error) {
	// Try to load .env file in development (ignore errors in production)
	_ = godotenv.Load()

	cfg := &Config{
		Server: ServerConfig{
			Host:                     getEnvOrDefault("SERVER_HOST", "0.0.0.0"),
			Port:                     getEnvAsIntOrDefault("SERVER_PORT", 8080),
			ReadTimeout:              getEnvAsDurationOrDefault("SERVER_READ_TIMEOUT", 15*time.Second),
			WriteTimeout:             getEnvAsDurationOrDefault("SERVER_WRITE_TIMEOUT", 15*time.Second),
			IdleTimeout:              getEnvAsDurationOrDefault("SERVER_IDLE_TIMEOUT", 60*time.Second),
			MaxProcessTry:            getEnvAsIntOrDefault("MAX_PROCESS_TRY", 10),
			FunctionExecutionTimeout: getEnvAsDurationOrDefault("FUNCTION_EXECUTION_TIMEOUT", 30*time.Second),
			LogLevel:                 getEnvOrDefault("LOG_LEVEL", "info"),
			FilesDir:                 getEnvOrDefault("FILES_DIR", "/files"),
			UserUploadMB:             getEnvAsIntOrDefault("USER_UPLOAD_MB", 10),
			UploadGraceMB:            getEnvAsIntOrDefault("UPLOAD_GRACE_MB", 2),
		},
		Database: DatabaseConfig{
			Host:        getEnvOrDefault("FUNK_DB_HOST", "localhost"),
			Port:        getEnvAsIntOrDefault("FUNK_DB_PORT", 5432),
			User:        os.Getenv("FUNK_DB_USER"),
			Password:    os.Getenv("FUNK_DB_PASSWORD"),
			Database:    os.Getenv("FUNK_DB_NAME"),
			MaxConns:    getEnvAsIntOrDefault("FUNK_DB_MAX_CONNS", 10),
			MinConns:    getEnvAsIntOrDefault("FUNK_DB_MIN_CONNS", 2),
			MaxIdleTime: getEnvAsDurationOrDefault("FUNK_DB_MAX_IDLE_TIME", 10*time.Minute),
		},
		Auth: AuthConfig{
			APIKey:             os.Getenv("API_KEY"),
			DisableAuth:        os.Getenv("DISABLE_AUTH") == "true",
			CORSAllowedOrigins: parseCORSOrigins(os.Getenv("CORS_ALLOWED_ORIGINS")),
			JWT: JWTConfig{
				Secret:     os.Getenv("JWT_SECRET"),
				Expiration: getEnvAsDurationOrDefault("JWT_EXPIRATION", 24*time.Hour),
			},
		},
	}

	// Validate required fields
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	return cfg, nil
}

// Validate checks that all required configuration values are present
func (c *Config) Validate() error {
	if c.Database.User == "" {
		return fmt.Errorf("FUNK_DB_USER is required")
	}
	if c.Database.Password == "" {
		return fmt.Errorf("FUNK_DB_PASSWORD is required")
	}
	if c.Database.Database == "" {
		return fmt.Errorf("FUNK_DB_NAME is required")
	}

	// Validate authentication configuration
	if !c.Auth.DisableAuth {
		if c.Auth.APIKey == "" {
			return fmt.Errorf("API_KEY is required when DISABLE_AUTH is not set to 'true'")
		}
		if len(c.Auth.APIKey) < 32 {
			return fmt.Errorf("API_KEY must be at least 32 characters long")
		}
	}

	// Validate JWT configuration (warn if secret is too short, but don't fail)
	if c.Auth.JWT.Secret != "" && len(c.Auth.JWT.Secret) < 32 {
		log.Printf("WARNING: JWT_SECRET is less than 32 characters, which may not be secure")
	}

	return nil
}

// ResolveFilesDir returns the configured files directory, defaulting to /files.
func (c *Config) ResolveFilesDir() string {
	if c == nil || c.Server.FilesDir == "" {
		return "/files"
	}
	return c.Server.FilesDir
}

const bytesPerMB = 1024 * 1024

// UserFileHardCapBytes is USER_UPLOAD_MB + UPLOAD_GRACE_MB in bytes.
func (c *Config) UserFileHardCapBytes() int64 {
	if c == nil {
		return int64(10+2) * bytesPerMB
	}
	return int64(c.Server.UserUploadMB+c.Server.UploadGraceMB) * bytesPerMB
}

// getEnvOrDefault returns the environment variable value or a default
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsIntOrDefault returns the environment variable as an integer or a default
func getEnvAsIntOrDefault(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}

// getEnvAsDurationOrDefault returns the environment variable as a duration or a default
func getEnvAsDurationOrDefault(key string, defaultValue time.Duration) time.Duration {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	value, err := time.ParseDuration(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}

// parseCORSOrigins parses comma-separated CORS origins
// Returns ["*"] if empty (allow all origins for development)
func parseCORSOrigins(value string) []string {
	if value == "" {
		return []string{"*"}
	}

	origins := []string{}
	for _, origin := range splitAndTrim(value, ",") {
		if origin != "" {
			origins = append(origins, origin)
		}
	}

	if len(origins) == 0 {
		return []string{"*"}
	}

	return origins
}

// splitAndTrim splits a string by delimiter and trims whitespace from each part
func splitAndTrim(s, delimiter string) []string {
	if s == "" {
		return []string{}
	}

	parts := []string{}
	for i := 0; i < len(s); {
		// Find next delimiter
		idx := i
		for idx < len(s) && string(s[idx]) != delimiter {
			idx++
		}

		// Extract and trim part
		part := s[i:idx]
		// Manual trim
		start := 0
		end := len(part)
		for start < end && (part[start] == ' ' || part[start] == '\t' || part[start] == '\n' || part[start] == '\r') {
			start++
		}
		for end > start && (part[end-1] == ' ' || part[end-1] == '\t' || part[end-1] == '\n' || part[end-1] == '\r') {
			end--
		}

		if start < end {
			parts = append(parts, part[start:end])
		}

		// Move past delimiter
		if idx < len(s) {
			i = idx + 1
		} else {
			break
		}
	}

	return parts
}
