package server

import (
	"strings"
	"testing"

	"trezo-funk/internal/config"

	"github.com/go-chi/chi/v5"
)

func TestUnitListRoutes_IncludesBuiltInEndpoints(t *testing.T) {
	router := chi.NewRouter()
	RegisterRoutes(router, &Server{
		cfg: &config.Config{
			Auth: config.AuthConfig{CORSAllowedOrigins: []string{"*"}},
		},
	})

	got := strings.Join(listRoutes(router), "\n")
	want := []string{
		"GET /health",
		"POST /api/auth/login",
		"POST /api/auth/sign-up",
		"POST /api/funk/{function-name}",
		"POST /api/upload",
		"POST /api/files",
		"GET /api/download/list",
		"GET /api/download/{id}",
		"POST /api/deploy",
		"DELETE /api/resource/{name}/delete",
		"POST /api/process/{function-name}/start",
		"POST /api/process/{function-name}/stop",
		"POST /api/process/{function-name}/disable",
		"POST /api/process/{function-name}/enable",
		"GET /api/status",
	}
	for _, route := range want {
		if !strings.Contains(got, route) {
			t.Errorf("missing %q in:\n%s", route, got)
		}
	}
}
