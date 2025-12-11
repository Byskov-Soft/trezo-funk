// Mocking strategy:
// - All operations use real HTTP handlers and middleware (no mocking needed)

package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"trezo-funk/internal/config"
)

func TestUnitRequireAPIKey_Success(t *testing.T) {
	cfg := &config.Config{
		Auth: config.AuthConfig{
			APIKey:      "12345678901234567890123456789012",
			DisableAuth: false,
		},
	}

	handler := RequireAPIKey(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("success"))
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer 12345678901234567890123456789012")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}
	if rec.Body.String() != "success" {
		t.Errorf("Expected body 'success', got '%s'", rec.Body.String())
	}
}

func TestUnitRequireAPIKey_MissingHeader(t *testing.T) {
	cfg := &config.Config{
		Auth: config.AuthConfig{
			APIKey:      "12345678901234567890123456789012",
			DisableAuth: false,
		},
	}

	handler := RequireAPIKey(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("Handler should not be called")
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", rec.Code)
	}
	if rec.Header().Get("Content-Type") != "application/json" {
		t.Errorf("Expected Content-Type application/json, got %s", rec.Header().Get("Content-Type"))
	}
	if !contains(rec.Body.String(), "unauthorized") {
		t.Errorf("Expected error message to contain 'unauthorized', got '%s'", rec.Body.String())
	}
}

func TestUnitRequireAPIKey_InvalidFormat(t *testing.T) {
	cfg := &config.Config{
		Auth: config.AuthConfig{
			APIKey:      "12345678901234567890123456789012",
			DisableAuth: false,
		},
	}

	handler := RequireAPIKey(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("Handler should not be called")
	}))

	tests := []struct {
		name   string
		header string
	}{
		{"no Bearer prefix", "12345678901234567890123456789012"},
		{"lowercase bearer", "bearer 12345678901234567890123456789012"},
		{"uppercase BEARER", "BEARER 12345678901234567890123456789012"},
		{"wrong prefix", "Token 12345678901234567890123456789012"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/test", nil)
			req.Header.Set("Authorization", tt.header)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusUnauthorized {
				t.Errorf("Expected status 401, got %d", rec.Code)
			}
		})
	}
}

func TestUnitRequireAPIKey_IncorrectKey(t *testing.T) {
	cfg := &config.Config{
		Auth: config.AuthConfig{
			APIKey:      "12345678901234567890123456789012",
			DisableAuth: false,
		},
	}

	handler := RequireAPIKey(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("Handler should not be called")
	}))

	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("Authorization", "Bearer wrongkey12345678901234567890123")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", rec.Code)
	}
}

func TestUnitRequireAPIKey_DisabledAuth(t *testing.T) {
	cfg := &config.Config{
		Auth: config.AuthConfig{
			APIKey:      "12345678901234567890123456789012",
			DisableAuth: true,
		},
	}

	handler := RequireAPIKey(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("success"))
	}))

	// Request without Authorization header should succeed when auth is disabled
	req := httptest.NewRequest("GET", "/test", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200 when auth disabled, got %d", rec.Code)
	}
	if rec.Body.String() != "success" {
		t.Errorf("Expected body 'success', got '%s'", rec.Body.String())
	}
}

func TestUnitSecureCompare_Equal(t *testing.T) {
	a := "12345678901234567890123456789012"
	b := "12345678901234567890123456789012"

	if !secureCompare(a, b) {
		t.Error("Expected secureCompare to return true for equal strings")
	}
}

func TestUnitSecureCompare_NotEqual(t *testing.T) {
	a := "12345678901234567890123456789012"
	b := "12345678901234567890123456789013"

	if secureCompare(a, b) {
		t.Error("Expected secureCompare to return false for different strings")
	}
}

func TestUnitSecureCompare_DifferentLengths(t *testing.T) {
	a := "12345678901234567890123456789012"
	b := "123456789012345678901234567890123"

	if secureCompare(a, b) {
		t.Error("Expected secureCompare to return false for different length strings")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && findSubstring(s, substr)
}

func findSubstring(s, substr string) bool {
	if len(substr) == 0 {
		return true
	}
	if len(s) < len(substr) {
		return false
	}
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

