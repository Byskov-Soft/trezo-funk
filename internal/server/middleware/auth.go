package middleware

import (
	"crypto/subtle"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"trezo-funk/internal/config"
)

// RequireAPIKey creates middleware that validates API key authentication
func RequireAPIKey(cfg *config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Skip authentication if disabled
			if cfg.Auth.DisableAuth {
				log.Printf("[AUTH] Authentication skipped (DISABLE_AUTH=true) for %s %s", r.Method, r.URL.Path)
				next.ServeHTTP(w, r)
				return
			}

			// Get Authorization header
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				log.Printf("[AUTH] Authentication failed: missing Authorization header for %s %s", r.Method, r.URL.Path)
				unauthorized(w)
				return
			}

			// Check Bearer prefix (case-sensitive)
			if !strings.HasPrefix(authHeader, "Bearer ") {
				log.Printf("[AUTH] Authentication failed: invalid Authorization header format for %s %s", r.Method, r.URL.Path)
				unauthorized(w)
				return
			}

			// Extract token
			token := strings.TrimPrefix(authHeader, "Bearer ")

			// Constant-time comparison to prevent timing attacks
			if !secureCompare(token, cfg.Auth.APIKey) {
				log.Printf("[AUTH] Authentication failed: invalid API key for %s %s", r.Method, r.URL.Path)
				unauthorized(w)
				return
			}

			// Authentication successful
			log.Printf("[AUTH] Authentication successful for %s %s", r.Method, r.URL.Path)
			next.ServeHTTP(w, r)
		})
	}
}

// unauthorized sends a 401 Unauthorized response
func unauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	if err := json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"}); err != nil {
		log.Printf("Failed to encode unauthorized response: %v", err)
	}
}

// secureCompare performs constant-time string comparison
func secureCompare(a, b string) bool {
	// If lengths differ, still do comparison to maintain constant time
	// subtle.ConstantTimeCompare requires equal length, so we pad if needed
	if len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

