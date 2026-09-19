// Mocking strategy:
// - All operations use real environment variables (no mocking needed)

package config

import (
	"os"
	"testing"
	"time"
)

func TestUnitLoad_AllEnvironmentVariablesSet(t *testing.T) {
	// Set all environment variables
	_ = os.Setenv("SERVER_HOST", "127.0.0.1")
	_ = os.Setenv("SERVER_PORT", "9090")
	_ = os.Setenv("SERVER_READ_TIMEOUT", "30s")
	_ = os.Setenv("SERVER_WRITE_TIMEOUT", "30s")
	_ = os.Setenv("SERVER_IDLE_TIMEOUT", "120s")
	_ = os.Setenv("FUNK_DB_HOST", "db.example.com")
	_ = os.Setenv("FUNK_DB_PORT", "5433")
	_ = os.Setenv("FUNK_DB_USER", "testuser")
	_ = os.Setenv("FUNK_DB_PASSWORD", "testpass")
	_ = os.Setenv("FUNK_DB_NAME", "testdb")
	_ = os.Setenv("FUNK_DB_MAX_CONNS", "20")
	_ = os.Setenv("FUNK_DB_MIN_CONNS", "5")
	_ = os.Setenv("FUNK_DB_MAX_IDLE_TIME", "15m")
	_ = os.Setenv("DISABLE_AUTH", "true")
	_ = os.Setenv("FILES_DIR", "/var/files")
	_ = os.Setenv("USER_UPLOAD_MB", "20")
	_ = os.Setenv("UPLOAD_GRACE_MB", "3")

	defer func() {
		_ = os.Unsetenv("SERVER_HOST")
		_ = os.Unsetenv("SERVER_PORT")
		_ = os.Unsetenv("SERVER_READ_TIMEOUT")
		_ = os.Unsetenv("SERVER_WRITE_TIMEOUT")
		_ = os.Unsetenv("SERVER_IDLE_TIMEOUT")
		_ = os.Unsetenv("FUNK_DB_HOST")
		_ = os.Unsetenv("FUNK_DB_PORT")
		_ = os.Unsetenv("FUNK_DB_USER")
		_ = os.Unsetenv("FUNK_DB_PASSWORD")
		_ = os.Unsetenv("FUNK_DB_NAME")
		_ = os.Unsetenv("FUNK_DB_MAX_CONNS")
		_ = os.Unsetenv("FUNK_DB_MIN_CONNS")
		_ = os.Unsetenv("FUNK_DB_MAX_IDLE_TIME")
		_ = os.Unsetenv("FILES_DIR")
		_ = os.Unsetenv("USER_UPLOAD_MB")
		_ = os.Unsetenv("UPLOAD_GRACE_MB")
	}()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if cfg.Server.Host != "127.0.0.1" {
		t.Errorf("Expected Server.Host to be '127.0.0.1', got '%s'", cfg.Server.Host)
	}
	if cfg.Server.Port != 9090 {
		t.Errorf("Expected Server.Port to be 9090, got %d", cfg.Server.Port)
	}
	if cfg.Server.ReadTimeout != 30*time.Second {
		t.Errorf("Expected Server.ReadTimeout to be 30s, got %v", cfg.Server.ReadTimeout)
	}
	if cfg.Database.Host != "db.example.com" {
		t.Errorf("Expected Database.Host to be 'db.example.com', got '%s'", cfg.Database.Host)
	}
	if cfg.Database.Port != 5433 {
		t.Errorf("Expected Database.Port to be 5433, got %d", cfg.Database.Port)
	}
	if cfg.Database.User != "testuser" {
		t.Errorf("Expected Database.User to be 'testuser', got '%s'", cfg.Database.User)
	}
	if cfg.Database.Password != "testpass" {
		t.Errorf("Expected Database.Password to be 'testpass', got '%s'", cfg.Database.Password)
	}
	if cfg.Database.Database != "testdb" {
		t.Errorf("Expected Database.Database to be 'testdb', got '%s'", cfg.Database.Database)
	}
	if cfg.Database.MaxConns != 20 {
		t.Errorf("Expected Database.MaxConns to be 20, got %d", cfg.Database.MaxConns)
	}
	if cfg.Database.MinConns != 5 {
		t.Errorf("Expected Database.MinConns to be 5, got %d", cfg.Database.MinConns)
	}
	if cfg.Database.MaxIdleTime != 15*time.Minute {
		t.Errorf("Expected Database.MaxIdleTime to be 15m, got %v", cfg.Database.MaxIdleTime)
	}
	if cfg.Server.FilesDir != "/var/files" {
		t.Errorf("Expected Server.FilesDir to be '/var/files', got '%s'", cfg.Server.FilesDir)
	}
	if cfg.Server.UserUploadMB != 20 {
		t.Errorf("Expected Server.UserUploadMB to be 20, got %d", cfg.Server.UserUploadMB)
	}
	if cfg.Server.UploadGraceMB != 3 {
		t.Errorf("Expected Server.UploadGraceMB to be 3, got %d", cfg.Server.UploadGraceMB)
	}
	if cfg.UserFileHardCapBytes() != 23*1024*1024 {
		t.Errorf("Expected hard cap 23MiB, got %d", cfg.UserFileHardCapBytes())
	}
}

func TestUnitLoad_MissingEnvironmentVariablesUsesDefaults(t *testing.T) {
	// Clear all environment variables except required ones
	os.Clearenv()
	_ = os.Setenv("FUNK_DB_USER", "testuser")
	_ = os.Setenv("FUNK_DB_PASSWORD", "testpass")
	_ = os.Setenv("FUNK_DB_NAME", "testdb")
	_ = os.Setenv("DISABLE_AUTH", "true")

	defer func() {
		os.Clearenv()
	}()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	// Check defaults
	if cfg.Server.Host != "0.0.0.0" {
		t.Errorf("Expected Server.Host default to be '0.0.0.0', got '%s'", cfg.Server.Host)
	}
	if cfg.Server.Port != 8080 {
		t.Errorf("Expected Server.Port default to be 8080, got %d", cfg.Server.Port)
	}
	if cfg.Server.ReadTimeout != 15*time.Second {
		t.Errorf("Expected Server.ReadTimeout default to be 15s, got %v", cfg.Server.ReadTimeout)
	}
	if cfg.Server.WriteTimeout != 15*time.Second {
		t.Errorf("Expected Server.WriteTimeout default to be 15s, got %v", cfg.Server.WriteTimeout)
	}
	if cfg.Server.IdleTimeout != 60*time.Second {
		t.Errorf("Expected Server.IdleTimeout default to be 60s, got %v", cfg.Server.IdleTimeout)
	}
	if cfg.Server.FilesDir != "/files" {
		t.Errorf("Expected Server.FilesDir default to be '/files', got '%s'", cfg.Server.FilesDir)
	}
	if cfg.Server.UserUploadMB != 10 {
		t.Errorf("Expected Server.UserUploadMB default to be 10, got %d", cfg.Server.UserUploadMB)
	}
	if cfg.Server.UploadGraceMB != 2 {
		t.Errorf("Expected Server.UploadGraceMB default to be 2, got %d", cfg.Server.UploadGraceMB)
	}
	if cfg.Database.Host != "localhost" {
		t.Errorf("Expected Database.Host default to be 'localhost', got '%s'", cfg.Database.Host)
	}
	if cfg.Database.Port != 5432 {
		t.Errorf("Expected Database.Port default to be 5432, got %d", cfg.Database.Port)
	}
	if cfg.Database.MaxConns != 10 {
		t.Errorf("Expected Database.MaxConns default to be 10, got %d", cfg.Database.MaxConns)
	}
	if cfg.Database.MinConns != 2 {
		t.Errorf("Expected Database.MinConns default to be 2, got %d", cfg.Database.MinConns)
	}
	if cfg.Database.MaxIdleTime != 10*time.Minute {
		t.Errorf("Expected Database.MaxIdleTime default to be 10m, got %v", cfg.Database.MaxIdleTime)
	}
	if !cfg.Auth.DisableAuth {
		t.Errorf("Expected Auth.DisableAuth to be true, got false")
	}
	if len(cfg.Auth.CORSAllowedOrigins) != 1 || cfg.Auth.CORSAllowedOrigins[0] != "*" {
		t.Errorf("Expected Auth.CORSAllowedOrigins default to be ['*'], got %v", cfg.Auth.CORSAllowedOrigins)
	}
}

func TestUnitLoad_InvalidIntegerValuesUsesDefaults(t *testing.T) {
	os.Clearenv()
	_ = os.Setenv("DISABLE_AUTH", "true")
	_ = os.Setenv("SERVER_PORT", "invalid")
	_ = os.Setenv("FUNK_DB_USER", "testuser")
	_ = os.Setenv("FUNK_DB_PASSWORD", "testpass")
	_ = os.Setenv("FUNK_DB_NAME", "testdb")
	_ = os.Setenv("FUNK_DB_PORT", "not-a-number")
	_ = os.Setenv("FUNK_DB_MAX_CONNS", "abc")
	_ = os.Setenv("FUNK_DB_MIN_CONNS", "xyz")

	defer func() {
		os.Clearenv()
	}()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	// Should use defaults for invalid integers
	if cfg.Server.Port != 8080 {
		t.Errorf("Expected Server.Port default to be 8080 for invalid value, got %d", cfg.Server.Port)
	}
	if cfg.Database.Port != 5432 {
		t.Errorf("Expected Database.Port default to be 5432 for invalid value, got %d", cfg.Database.Port)
	}
	if cfg.Database.MaxConns != 10 {
		t.Errorf("Expected Database.MaxConns default to be 10 for invalid value, got %d", cfg.Database.MaxConns)
	}
	if cfg.Database.MinConns != 2 {
		t.Errorf("Expected Database.MinConns default to be 2 for invalid value, got %d", cfg.Database.MinConns)
	}
}

func TestUnitLoad_InvalidDurationValuesUsesDefaults(t *testing.T) {
	os.Clearenv()
	_ = os.Setenv("FUNK_DB_USER", "testuser")
	_ = os.Setenv("FUNK_DB_PASSWORD", "testpass")
	_ = os.Setenv("FUNK_DB_NAME", "testdb")
	_ = os.Setenv("FUNK_DB_MAX_IDLE_TIME", "xyz")
	_ = os.Setenv("DISABLE_AUTH", "true")
	_ = os.Setenv("SERVER_READ_TIMEOUT", "invalid-duration")
	_ = os.Setenv("SERVER_WRITE_TIMEOUT", "not-a-duration")
	_ = os.Setenv("SERVER_IDLE_TIMEOUT", "bad")

	defer func() {
		os.Clearenv()
	}()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	// Should use defaults for invalid durations
	if cfg.Server.ReadTimeout != 15*time.Second {
		t.Errorf("Expected Server.ReadTimeout default to be 15s for invalid value, got %v", cfg.Server.ReadTimeout)
	}
	if cfg.Server.WriteTimeout != 15*time.Second {
		t.Errorf("Expected Server.WriteTimeout default to be 15s for invalid value, got %v", cfg.Server.WriteTimeout)
	}
	if cfg.Server.IdleTimeout != 60*time.Second {
		t.Errorf("Expected Server.IdleTimeout default to be 60s for invalid value, got %v", cfg.Server.IdleTimeout)
	}
	if cfg.Database.MaxIdleTime != 10*time.Minute {
		t.Errorf("Expected Database.MaxIdleTime default to be 10m for invalid value, got %v", cfg.Database.MaxIdleTime)
	}
}

func TestUnitValidate_AllRequiredFieldsPresent(t *testing.T) {
	cfg := &Config{
		Database: DatabaseConfig{
			User:     "testuser",
			Password: "testpass",
			Database: "testdb",
		},
		Auth: AuthConfig{
			DisableAuth: true,
		},
	}

	err := cfg.Validate()
	if err != nil {
		t.Errorf("Validate() should not return error when all required fields are present, got: %v", err)
	}
}

func TestUnitValidate_MissingDB_USER(t *testing.T) {
	cfg := &Config{
		Database: DatabaseConfig{
			Password: "testpass",
			Database: "testdb",
		},
	}

	err := cfg.Validate()
	if err == nil {
		t.Error("Validate() should return error when FUNK_DB_USER is missing")
	}
	if err.Error() != "FUNK_DB_USER is required" {
		t.Errorf("Expected error message 'FUNK_DB_USER is required', got: %v", err)
	}
}

func TestUnitValidate_MissingDB_PASSWORD(t *testing.T) {
	cfg := &Config{
		Database: DatabaseConfig{
			User:     "testuser",
			Database: "testdb",
		},
	}

	err := cfg.Validate()
	if err == nil {
		t.Error("Validate() should return error when FUNK_DB_PASSWORD is missing")
	}
	if err.Error() != "FUNK_DB_PASSWORD is required" {
		t.Errorf("Expected error message 'FUNK_DB_PASSWORD is required', got: %v", err)
	}
}

func TestUnitValidate_MissingDB_NAME(t *testing.T) {
	cfg := &Config{
		Database: DatabaseConfig{
			User:     "testuser",
			Password: "testpass",
		},
	}

	err := cfg.Validate()
	if err == nil {
		t.Error("Validate() should return error when FUNK_DB_NAME is missing")
	}
	if err.Error() != "FUNK_DB_NAME is required" {
		t.Errorf("Expected error message 'FUNK_DB_NAME is required', got: %v", err)
	}
}

func TestUnitGetEnvOrDefault(t *testing.T) {
	tests := []struct {
		name         string
		envValue     string
		defaultValue string
		expected     string
	}{
		{
			name:         "env var set",
			envValue:     "custom-value",
			defaultValue: "default",
			expected:     "custom-value",
		},
		{
			name:         "env var empty",
			envValue:     "",
			defaultValue: "default",
			expected:     "default",
		},
		{
			name:         "env var not set",
			envValue:     "", // Not set
			defaultValue: "default",
			expected:     "default",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key := "TEST_ENV_VAR"
			if tt.envValue != "" {
				_ = os.Setenv(key, tt.envValue)
			} else {
				_ = os.Unsetenv(key)
			}
			defer func() { _ = os.Unsetenv(key) }()

			result := getEnvOrDefault(key, tt.defaultValue)
			if result != tt.expected {
				t.Errorf("getEnvOrDefault() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestUnitGetEnvAsIntOrDefault(t *testing.T) {
	tests := []struct {
		name         string
		envValue     string
		defaultValue int
		expected     int
	}{
		{
			name:         "valid integer",
			envValue:     "42",
			defaultValue: 10,
			expected:     42,
		},
		{
			name:         "invalid integer",
			envValue:     "not-a-number",
			defaultValue: 10,
			expected:     10,
		},
		{
			name:         "empty string",
			envValue:     "",
			defaultValue: 10,
			expected:     10,
		},
		{
			name:         "env var not set",
			envValue:     "", // Not set
			defaultValue: 10,
			expected:     10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key := "TEST_INT_VAR"
			if tt.envValue != "" {
				_ = os.Setenv(key, tt.envValue)
			} else {
				_ = os.Unsetenv(key)
			}
			defer func() { _ = os.Unsetenv(key) }()

			result := getEnvAsIntOrDefault(key, tt.defaultValue)
			if result != tt.expected {
				t.Errorf("getEnvAsIntOrDefault() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestUnitGetEnvAsDurationOrDefault(t *testing.T) {
	tests := []struct {
		name         string
		envValue     string
		defaultValue time.Duration
		expected     time.Duration
	}{
		{
			name:         "valid duration",
			envValue:     "30s",
			defaultValue: 10 * time.Second,
			expected:     30 * time.Second,
		},
		{
			name:         "invalid duration",
			envValue:     "not-a-duration",
			defaultValue: 10 * time.Second,
			expected:     10 * time.Second,
		},
		{
			name:         "empty string",
			envValue:     "",
			defaultValue: 10 * time.Second,
			expected:     10 * time.Second,
		},
		{
			name:         "env var not set",
			envValue:     "", // Not set
			defaultValue: 10 * time.Second,
			expected:     10 * time.Second,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key := "TEST_DURATION_VAR"
			if tt.envValue != "" {
				_ = os.Setenv(key, tt.envValue)
			} else {
				_ = os.Unsetenv(key)
			}
			defer func() { _ = os.Unsetenv(key) }()

			result := getEnvAsDurationOrDefault(key, tt.defaultValue)
			if result != tt.expected {
				t.Errorf("getEnvAsDurationOrDefault() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestUnitValidate_APIKeyRequired_WhenAuthEnabled(t *testing.T) {
	cfg := &Config{
		Database: DatabaseConfig{
			User:     "testuser",
			Password: "testpass",
			Database: "testdb",
		},
		Auth: AuthConfig{
			DisableAuth: false,
			APIKey:      "",
		},
	}

	err := cfg.Validate()
	if err == nil {
		t.Error("Validate() should return error when API_KEY is missing and auth is enabled")
	}
	if err.Error() != "API_KEY is required when DISABLE_AUTH is not set to 'true'" {
		t.Errorf("Expected error about API_KEY required, got: %v", err)
	}
}

func TestUnitValidate_APIKeyMinimumLength(t *testing.T) {
	cfg := &Config{
		Database: DatabaseConfig{
			User:     "testuser",
			Password: "testpass",
			Database: "testdb",
		},
		Auth: AuthConfig{
			DisableAuth: false,
			APIKey:      "short",
		},
	}

	err := cfg.Validate()
	if err == nil {
		t.Error("Validate() should return error when API_KEY is too short")
	}
	if err.Error() != "API_KEY must be at least 32 characters long" {
		t.Errorf("Expected error about API_KEY length, got: %v", err)
	}
}

func TestUnitValidate_APIKeyNotRequired_WhenAuthDisabled(t *testing.T) {
	cfg := &Config{
		Database: DatabaseConfig{
			User:     "testuser",
			Password: "testpass",
			Database: "testdb",
		},
		Auth: AuthConfig{
			DisableAuth: true,
			APIKey:      "",
		},
	}

	err := cfg.Validate()
	if err != nil {
		t.Errorf("Validate() should not return error when auth is disabled, got: %v", err)
	}
}

func TestUnitValidate_ValidAPIKey(t *testing.T) {
	cfg := &Config{
		Database: DatabaseConfig{
			User:     "testuser",
			Password: "testpass",
			Database: "testdb",
		},
		Auth: AuthConfig{
			DisableAuth: false,
			APIKey:      "12345678901234567890123456789012", // 32 characters
		},
	}

	err := cfg.Validate()
	if err != nil {
		t.Errorf("Validate() should not return error with valid API key, got: %v", err)
	}
}

func TestUnitLoad_DisableAuthExactMatch(t *testing.T) {
	tests := []struct {
		name     string
		envValue string
		expected bool
	}{
		{
			name:     "exact true",
			envValue: "true",
			expected: true,
		},
		{
			name:     "uppercase True",
			envValue: "True",
			expected: false,
		},
		{
			name:     "uppercase TRUE",
			envValue: "TRUE",
			expected: false,
		},
		{
			name:     "numeric 1",
			envValue: "1",
			expected: false,
		},
		{
			name:     "yes",
			envValue: "yes",
			expected: false,
		},
		{
			name:     "empty",
			envValue: "",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			os.Clearenv()
			_ = os.Setenv("FUNK_DB_USER", "testuser")
			_ = os.Setenv("FUNK_DB_PASSWORD", "testpass")
			_ = os.Setenv("FUNK_DB_NAME", "testdb")
			if tt.envValue != "" {
				_ = os.Setenv("DISABLE_AUTH", tt.envValue)
			}
			if !tt.expected {
				// Need valid API key when auth is enabled
				_ = os.Setenv("API_KEY", "12345678901234567890123456789012")
			}

			defer os.Clearenv()

			cfg, err := Load()
			if err != nil {
				t.Fatalf("Load() failed: %v", err)
			}

			if cfg.Auth.DisableAuth != tt.expected {
				t.Errorf("Expected DisableAuth to be %v, got %v", tt.expected, cfg.Auth.DisableAuth)
			}
		})
	}
}

func TestUnitParseCORSOrigins_Default(t *testing.T) {
	result := parseCORSOrigins("")
	if len(result) != 1 || result[0] != "*" {
		t.Errorf("Expected ['*'] for empty input, got %v", result)
	}
}

func TestUnitParseCORSOrigins_Single(t *testing.T) {
	result := parseCORSOrigins("https://example.com")
	if len(result) != 1 || result[0] != "https://example.com" {
		t.Errorf("Expected ['https://example.com'], got %v", result)
	}
}

func TestUnitParseCORSOrigins_Multiple(t *testing.T) {
	result := parseCORSOrigins("http://localhost:3000,https://example.com")
	if len(result) != 2 || result[0] != "http://localhost:3000" || result[1] != "https://example.com" {
		t.Errorf("Expected two origins, got %v", result)
	}
}

func TestUnitParseCORSOrigins_WithWhitespace(t *testing.T) {
	result := parseCORSOrigins("  http://localhost:3000  ,  https://example.com  ")
	if len(result) != 2 || result[0] != "http://localhost:3000" || result[1] != "https://example.com" {
		t.Errorf("Expected trimmed origins, got %v", result)
	}
}

func TestUnitLoad_JWTConfiguration(t *testing.T) {
	os.Clearenv()
	_ = os.Setenv("FUNK_DB_USER", "testuser")
	_ = os.Setenv("FUNK_DB_PASSWORD", "testpass")
	_ = os.Setenv("FUNK_DB_NAME", "testdb")
	_ = os.Setenv("DISABLE_AUTH", "true")
	_ = os.Setenv("JWT_SECRET", "my-secret-key-that-is-at-least-32-characters-long")
	_ = os.Setenv("JWT_EXPIRATION", "1h")

	defer os.Clearenv()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if cfg.Auth.JWT.Secret != "my-secret-key-that-is-at-least-32-characters-long" {
		t.Errorf("Expected JWT.Secret to be set, got '%s'", cfg.Auth.JWT.Secret)
	}
	if cfg.Auth.JWT.Expiration != 1*time.Hour {
		t.Errorf("Expected JWT.Expiration to be 1h, got %v", cfg.Auth.JWT.Expiration)
	}
}

func TestUnitLoad_JWTConfigurationDefaults(t *testing.T) {
	os.Clearenv()
	_ = os.Setenv("FUNK_DB_USER", "testuser")
	_ = os.Setenv("FUNK_DB_PASSWORD", "testpass")
	_ = os.Setenv("FUNK_DB_NAME", "testdb")
	_ = os.Setenv("DISABLE_AUTH", "true")

	defer os.Clearenv()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if cfg.Auth.JWT.Secret != "" {
		t.Errorf("Expected JWT.Secret to be empty by default, got '%s'", cfg.Auth.JWT.Secret)
	}
	if cfg.Auth.JWT.Expiration != 24*time.Hour {
		t.Errorf("Expected JWT.Expiration default to be 24h, got %v", cfg.Auth.JWT.Expiration)
	}
}

func TestUnitLoad_JWTConfigurationInvalidDuration(t *testing.T) {
	os.Clearenv()
	_ = os.Setenv("FUNK_DB_USER", "testuser")
	_ = os.Setenv("FUNK_DB_PASSWORD", "testpass")
	_ = os.Setenv("FUNK_DB_NAME", "testdb")
	_ = os.Setenv("DISABLE_AUTH", "true")
	_ = os.Setenv("JWT_EXPIRATION", "invalid-duration")

	defer os.Clearenv()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	// Should use default when invalid duration is provided
	if cfg.Auth.JWT.Expiration != 24*time.Hour {
		t.Errorf("Expected JWT.Expiration to default to 24h for invalid value, got %v", cfg.Auth.JWT.Expiration)
	}
}
