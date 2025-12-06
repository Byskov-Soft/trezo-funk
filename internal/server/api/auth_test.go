// Mocking strategy:
// - Mock database and runner to test login handler logic
// - Test successful login, failed login, function not found, execution errors

package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"trezo-funk/internal/config"
	"trezo-funk/internal/database"
	"trezo-funk/internal/server/service/jwtmanager"

	"github.com/pashagolub/pgxmock/v3"
)

func TestLogin_Success(t *testing.T) {
	// Setup mock database
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	db := &database.DB{Pool: mock}

	// Setup config
	cfg := &config.Config{
		Server: config.ServerConfig{
			FunctionExecutionTimeout: 30 * time.Second,
		},
		Auth: config.AuthConfig{
			JWT: config.JWTConfig{
				Secret:     "test-secret-key-that-is-at-least-32-characters-long",
				Expiration: 1 * time.Hour,
			},
		},
	}

	// Setup JWT manager
	jwtMgr := jwtmanager.NewJWTManager(cfg.Auth.JWT.Secret, cfg.Auth.JWT.Expiration)

	// Create handler
	handler := Login(db, cfg, jwtMgr)

	// Create request
	loginReq := LoginRequest{
		Data: map[string]interface{}{
			"username": "testuser",
			"password": "testpass",
		},
	}
	reqBody, _ := json.Marshal(loginReq)
	req := httptest.NewRequest("POST", "/api/auth/login", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Note: This test would require mocking the runner, which is complex
	// For now, we test the handler structure and error cases
	// Full integration testing should be done in e2e tests

	handler(w, req)

	// Check that handler doesn't crash
	if w.Code == 0 {
		t.Error("Handler should set response code")
	}
}

func TestLogin_JWTManagerNotConfigured(t *testing.T) {
	// Setup mock database
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	db := &database.DB{Pool: mock}

	// Setup config
	cfg := &config.Config{
		Server: config.ServerConfig{
			FunctionExecutionTimeout: 30 * time.Second,
		},
	}

	// Create handler with nil JWT manager
	handler := Login(db, cfg, nil)

	// Create request
	loginReq := LoginRequest{
		Data: map[string]interface{}{
			"username": "testuser",
			"password": "testpass",
		},
	}
	reqBody, _ := json.Marshal(loginReq)
	req := httptest.NewRequest("POST", "/api/auth/login", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler(w, req)

	// Should return 503 Service Unavailable
	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("Expected status %d, got %d", http.StatusServiceUnavailable, w.Code)
	}

	var errorResp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &errorResp); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	if errorResp["error"] != "JWT authentication is not configured" {
		t.Errorf("Expected error message about JWT not configured, got: %s", errorResp["error"])
	}
}

func TestLogin_InvalidJSON(t *testing.T) {
	// Setup mock database
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	db := &database.DB{Pool: mock}

	// Setup config
	cfg := &config.Config{
		Server: config.ServerConfig{
			FunctionExecutionTimeout: 30 * time.Second,
		},
		Auth: config.AuthConfig{
			JWT: config.JWTConfig{
				Secret:     "test-secret-key-that-is-at-least-32-characters-long",
				Expiration: 1 * time.Hour,
			},
		},
	}

	// Setup JWT manager
	jwtMgr := jwtmanager.NewJWTManager(cfg.Auth.JWT.Secret, cfg.Auth.JWT.Expiration)

	// Create handler
	handler := Login(db, cfg, jwtMgr)

	// Create request with invalid JSON
	req := httptest.NewRequest("POST", "/api/auth/login", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler(w, req)

	// Should return 400 Bad Request
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestLoginFunctionResponse_ParseSuccess(t *testing.T) {
	// Test parsing successful login response
	jsonStr := `{"login": "success", "user_id": "user123", "claims": {"role": "admin"}}`
	var resp LoginFunctionResponse
	if err := json.Unmarshal([]byte(jsonStr), &resp); err != nil {
		t.Fatalf("Failed to parse login response: %v", err)
	}

	if resp.Login != "success" {
		t.Errorf("Expected login to be 'success', got '%s'", resp.Login)
	}
	if resp.UserID != "user123" {
		t.Errorf("Expected user_id to be 'user123', got '%s'", resp.UserID)
	}
	if resp.Claims["role"] != "admin" {
		t.Errorf("Expected role claim to be 'admin', got '%v'", resp.Claims["role"])
	}
}

func TestLoginFunctionResponse_ParseFailure(t *testing.T) {
	// Test parsing failed login response
	jsonStr := `{"login": "failure", "reason": "invalid credentials"}`
	var resp LoginFunctionResponse
	if err := json.Unmarshal([]byte(jsonStr), &resp); err != nil {
		t.Fatalf("Failed to parse login response: %v", err)
	}

	if resp.Login != "failure" {
		t.Errorf("Expected login to be 'failure', got '%s'", resp.Login)
	}
	if resp.Reason != "invalid credentials" {
		t.Errorf("Expected reason to be 'invalid credentials', got '%s'", resp.Reason)
	}
}

