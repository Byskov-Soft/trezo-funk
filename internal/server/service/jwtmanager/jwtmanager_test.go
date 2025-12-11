// Mocking strategy:
// - JWT operations are deterministic and don't require external dependencies
// - Tests validate token generation, parsing, expiration, and tampering

package jwtmanager

import (
	"testing"
	"time"
)

func TestUnitNewJWTManager(t *testing.T) {
	secret := "test-secret-key-that-is-at-least-32-characters-long"
	expiration := 1 * time.Hour

	jm := NewJWTManager(secret, expiration)

	if jm == nil {
		t.Fatal("NewJWTManager() returned nil")
	}
	if len(jm.secret) == 0 {
		t.Error("JWTManager secret should not be empty")
	}
	if jm.expiration != expiration {
		t.Errorf("Expected expiration to be %v, got %v", expiration, jm.expiration)
	}
}

func TestUnitGenerateToken_Valid(t *testing.T) {
	secret := "test-secret-key-that-is-at-least-32-characters-long"
	expiration := 1 * time.Hour
	jm := NewJWTManager(secret, expiration)

	userID := "user123"
	customClaims := map[string]interface{}{
		"role": "admin",
		"org":  "example",
	}

	token, err := jm.GenerateToken(userID, customClaims)
	if err != nil {
		t.Fatalf("GenerateToken() failed: %v", err)
	}

	if token == "" {
		t.Error("Generated token should not be empty")
	}

	// Token should have three parts (header.payload.signature)
	parts := splitToken(token)
	if len(parts) != 3 {
		t.Errorf("Expected token to have 3 parts, got %d", len(parts))
	}
}

func TestUnitValidateToken_Valid(t *testing.T) {
	secret := "test-secret-key-that-is-at-least-32-characters-long"
	expiration := 1 * time.Hour
	jm := NewJWTManager(secret, expiration)

	userID := "user123"
	customClaims := map[string]interface{}{
		"role": "admin",
	}

	token, err := jm.GenerateToken(userID, customClaims)
	if err != nil {
		t.Fatalf("GenerateToken() failed: %v", err)
	}

	claims, err := jm.ValidateToken(token)
	if err != nil {
		t.Fatalf("ValidateToken() failed: %v", err)
	}

	if claims.UserID != userID {
		t.Errorf("Expected UserID to be '%s', got '%s'", userID, claims.UserID)
	}

	if claims.Custom["role"] != "admin" {
		t.Errorf("Expected custom claim 'role' to be 'admin', got '%v'", claims.Custom["role"])
	}
}

func TestUnitValidateToken_Expired(t *testing.T) {
	secret := "test-secret-key-that-is-at-least-32-characters-long"
	expiration := -1 * time.Hour // Negative expiration means already expired
	jm := NewJWTManager(secret, expiration)

	userID := "user123"
	token, err := jm.GenerateToken(userID, nil)
	if err != nil {
		t.Fatalf("GenerateToken() failed: %v", err)
	}

	// Wait a bit to ensure token is expired
	time.Sleep(100 * time.Millisecond)

	_, err = jm.ValidateToken(token)
	if err == nil {
		t.Error("ValidateToken() should fail for expired token")
	}
}

func TestUnitValidateToken_Tampered(t *testing.T) {
	secret := "test-secret-key-that-is-at-least-32-characters-long"
	expiration := 1 * time.Hour
	jm := NewJWTManager(secret, expiration)

	userID := "user123"
	token, err := jm.GenerateToken(userID, nil)
	if err != nil {
		t.Fatalf("GenerateToken() failed: %v", err)
	}

	// Tamper with token (change a character in the signature)
	tamperedToken := token[:len(token)-1] + "X"

	_, err = jm.ValidateToken(tamperedToken)
	if err == nil {
		t.Error("ValidateToken() should fail for tampered token")
	}
}

func TestUnitValidateToken_Malformed(t *testing.T) {
	secret := "test-secret-key-that-is-at-least-32-characters-long"
	expiration := 1 * time.Hour
	jm := NewJWTManager(secret, expiration)

	malformedTokens := []string{
		"not-a-jwt-token",
		"header.payload",           // Missing signature
		"header",                    // Only one part
		"header.payload.signature.extra", // Too many parts
		"",                          // Empty
	}

	for _, token := range malformedTokens {
		_, err := jm.ValidateToken(token)
		if err == nil {
			t.Errorf("ValidateToken() should fail for malformed token: %s", token)
		}
	}
}

func TestUnitValidateToken_WrongSecret(t *testing.T) {
	secret1 := "test-secret-key-that-is-at-least-32-characters-long"
	secret2 := "different-secret-key-that-is-at-least-32-characters"
	expiration := 1 * time.Hour

	jm1 := NewJWTManager(secret1, expiration)
	jm2 := NewJWTManager(secret2, expiration)

	userID := "user123"
	token, err := jm1.GenerateToken(userID, nil)
	if err != nil {
		t.Fatalf("GenerateToken() failed: %v", err)
	}

	// Try to validate with different secret
	_, err = jm2.ValidateToken(token)
	if err == nil {
		t.Error("ValidateToken() should fail when using wrong secret")
	}
}

func TestUnitGenerateToken_CustomClaims(t *testing.T) {
	secret := "test-secret-key-that-is-at-least-32-characters-long"
	expiration := 1 * time.Hour
	jm := NewJWTManager(secret, expiration)

	userID := "user123"
	customClaims := map[string]interface{}{
		"role":    "admin",
		"org":     "example",
		"enabled": true,
		"count":   42,
	}

	token, err := jm.GenerateToken(userID, customClaims)
	if err != nil {
		t.Fatalf("GenerateToken() failed: %v", err)
	}

	claims, err := jm.ValidateToken(token)
	if err != nil {
		t.Fatalf("ValidateToken() failed: %v", err)
	}

	if claims.Custom["role"] != "admin" {
		t.Errorf("Expected custom claim 'role' to be 'admin', got '%v'", claims.Custom["role"])
	}
	if claims.Custom["org"] != "example" {
		t.Errorf("Expected custom claim 'org' to be 'example', got '%v'", claims.Custom["org"])
	}
	if claims.Custom["enabled"] != true {
		t.Errorf("Expected custom claim 'enabled' to be true, got '%v'", claims.Custom["enabled"])
	}
	if claims.Custom["count"] != float64(42) { // JSON numbers are float64
		t.Errorf("Expected custom claim 'count' to be 42, got '%v'", claims.Custom["count"])
	}
}

// Helper function to split JWT token into parts
func splitToken(token string) []string {
	parts := []string{}
	current := ""
	for _, char := range token {
		if char == '.' {
			if current != "" {
				parts = append(parts, current)
				current = ""
			}
		} else {
			current += string(char)
		}
	}
	if current != "" {
		parts = append(parts, current)
	}
	return parts
}

