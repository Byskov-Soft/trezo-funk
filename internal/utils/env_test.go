package utils

import (
	"os"
	"testing"
)

func TestUnitBuildCommandEnvironment(t *testing.T) {
	// Set a test environment variable
	originalValue := os.Getenv("TEST_VAR")
	defer func() {
		if originalValue != "" {
			os.Setenv("TEST_VAR", originalValue)
		} else {
			os.Unsetenv("TEST_VAR")
		}
	}()
	os.Setenv("TEST_VAR", "original_value")

	envVars := map[string]string{
		"CUSTOM_VAR1": "value1",
		"CUSTOM_VAR2": "value2",
	}
	jsonOutPath := "/tmp/output.json"

	env := BuildCommandEnvironment(envVars, jsonOutPath, "http", 8080)

	// Verify environment includes original environment
	foundTestVar := false
	for _, e := range env {
		if e == "TEST_VAR=original_value" {
			foundTestVar = true
			break
		}
	}
	if !foundTestVar {
		t.Error("Expected to find TEST_VAR in environment")
	}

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
}

func TestUnitBuildCommandEnvironment_EmptyEnvVars(t *testing.T) {
	jsonOutPath := "/tmp/output.json"

	env := BuildCommandEnvironment(map[string]string{}, jsonOutPath, "http", 8080)

	// Should still include system environment and SRV_* variables
	if len(env) == 0 {
		t.Error("Expected environment to include at least system environment variables")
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
}

func TestUnitBuildCommandEnvironment_OverridesSystemEnv(t *testing.T) {
	// Set a system environment variable
	os.Setenv("TEST_OVERRIDE", "system_value")
	defer os.Unsetenv("TEST_OVERRIDE")

	envVars := map[string]string{
		"TEST_OVERRIDE": "custom_value",
	}
	jsonOutPath := "/tmp/output.json"

	env := BuildCommandEnvironment(envVars, jsonOutPath, "http", 8080)

	// Verify custom value is used (should appear later in the slice, overriding system value)
	foundCustom := false
	for _, e := range env {
		if e == "TEST_OVERRIDE=custom_value" {
			foundCustom = true
		}
		// System value might also be present, but custom should override
	}
	if !foundCustom {
		t.Error("Expected to find custom TEST_OVERRIDE value in environment")
	}
}

