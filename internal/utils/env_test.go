package utils

import (
	"os"
	"slices"
	"strings"
	"testing"
)

func TestUnitBuildCommandEnvironment(t *testing.T) {
	envVars := map[string]string{
		"CUSTOM_VAR1": "value1",
		"CUSTOM_VAR2": "value2",
	}
	jsonOutPath := "/tmp/output.json"

	env := BuildCommandEnvironment(envVars, jsonOutPath, "http", 8080, "/files")

	// Verify custom environment variables are included
	foundCustomVar1 := false
	foundCustomVar2 := false
	for _, e := range env {
		if e == "CUSTOM_VAR1=value1" {
			foundCustomVar1 = true
		}
		if e == "CUSTOM_VAR2=value2" {
			foundCustomVar2 = true
		}
	}
	if !foundCustomVar1 {
		t.Error("Expected to find CUSTOM_VAR1 in environment")
	}
	if !foundCustomVar2 {
		t.Error("Expected to find CUSTOM_VAR2 in environment")
	}

	// Verify SRV_JSON_OUT is included
	foundJSONOut := false
	for _, e := range env {
		if e == "SRV_JSON_OUT=/tmp/output.json" {
			foundJSONOut = true
			break
		}
	}
	if !foundJSONOut {
		t.Error("Expected to find SRV_JSON_OUT in environment")
	}

	// Verify SRV_PROTOCOL is included
	foundProtocol := false
	for _, e := range env {
		if e == "SRV_PROTOCOL=http" {
			foundProtocol = true
			break
		}
	}
	if !foundProtocol {
		t.Error("Expected to find SRV_PROTOCOL in environment")
	}

	// Verify SRV_PORT is included
	foundPort := false
	for _, e := range env {
		if e == "SRV_PORT=8080" {
			foundPort = true
			break
		}
	}
	if !foundPort {
		t.Error("Expected to find SRV_PORT in environment")
	}

	if !envContains(env, "SRV_FILES_DIR=/files") {
		t.Error("Expected to find SRV_FILES_DIR in environment")
	}
}

func TestUnitBuildCommandEnvironment_EmptyEnvVars(t *testing.T) {
	jsonOutPath := "/tmp/output.json"

	env := BuildCommandEnvironment(map[string]string{}, jsonOutPath, "http", 8080, "/custom/files")

	// Verify SRV_JSON_OUT is included
	foundJSONOut := false
	for _, e := range env {
		if e == "SRV_JSON_OUT=/tmp/output.json" {
			foundJSONOut = true
			break
		}
	}
	if !foundJSONOut {
		t.Error("Expected to find SRV_JSON_OUT in environment")
	}

	// Verify SRV_PROTOCOL is included
	foundProtocol := false
	for _, e := range env {
		if e == "SRV_PROTOCOL=http" {
			foundProtocol = true
			break
		}
	}
	if !foundProtocol {
		t.Error("Expected to find SRV_PROTOCOL in environment")
	}

	// Verify SRV_PORT is included
	foundPort := false
	for _, e := range env {
		if e == "SRV_PORT=8080" {
			foundPort = true
			break
		}
	}
	if !foundPort {
		t.Error("Expected to find SRV_PORT in environment")
	}

	if !envContains(env, "SRV_FILES_DIR=/custom/files") {
		t.Error("Expected to find SRV_FILES_DIR=/custom/files in environment")
	}
}

func TestUnitBuildCommandEnvironment_DefaultFilesDir(t *testing.T) {
	env := BuildCommandEnvironment(map[string]string{}, "/tmp/output.json", "http", 8080, "")
	if !envContains(env, "SRV_FILES_DIR=/files") {
		t.Error("Expected empty filesDir to default to /files")
	}
}

func TestUnitBuildCommandEnvironment_InheritsOnlyAllowedVariables(t *testing.T) {
	allowed := []string{
		"PATH", "HOME", "TZ", "TMPDIR", "LANG", "SSL_CERT_FILE", "SSL_CERT_DIR",
		"HTTP_PROXY", "HTTPS_PROXY", "NO_PROXY", "http_proxy", "https_proxy", "no_proxy",
	}
	for _, name := range allowed {
		t.Setenv(name, "server-"+name)
	}
	secrets := []string{"API_KEY", "JWT_SECRET", "FUNK_DB_PASSWORD", "FUNK_DB_USER", "UNLISTED"}
	for _, name := range secrets {
		t.Setenv(name, "secret")
	}

	env := BuildCommandEnvironment(map[string]string{}, "/tmp/output.json", "http", 8080, "/files")

	for _, name := range allowed {
		if !envContains(env, name+"=server-"+name) {
			t.Errorf("Expected %s to be inherited", name)
		}
	}
	for _, entry := range env {
		name, _, _ := strings.Cut(entry, "=")
		if slices.Contains(secrets, name) {
			t.Errorf("Expected %s to be withheld", name)
		}
	}
}

func TestUnitBuildCommandEnvironment_DeployedVariablesOverrideInherited(t *testing.T) {
	t.Setenv("TZ", "server")

	env := BuildCommandEnvironment(map[string]string{"TZ": "deployed"}, "/tmp/output.json", "http", 8080, "/files")

	// exec.Cmd uses the last value of a duplicated key.
	if last := slices.Index(env, "TZ=deployed"); last < 0 || last < slices.Index(env, "TZ=server") {
		t.Errorf("Expected the deployed TZ to come after the server's, got %v", env)
	}
}

func TestUnitBuildDeployedEnvironment_NeverNil(t *testing.T) {
	for _, name := range inheritedEnvVars {
		t.Setenv(name, "")
		os.Unsetenv(name)
	}

	if env := BuildDeployedEnvironment(nil); env == nil {
		t.Error("A nil environment would make exec.Cmd inherit the server's")
	}
}

func envContains(env []string, want string) bool {
	for _, e := range env {
		if e == want {
			return true
		}
	}
	return false
}

