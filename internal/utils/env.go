package utils

import (
	"fmt"
	"os"
	"strconv"
)

// BuildCommandEnvironment builds environment variable slice for exec.Cmd.
// It adds server-provided environment variables with SRV_ prefix.
func BuildCommandEnvironment(envVars map[string]string, jsonOutPath string, protocol string, port int, filesDir string) []string {
	env := os.Environ() // Start with current environment
	for key, value := range envVars {
		env = append(env, fmt.Sprintf("%s=%s", key, value))
	}
	// Add SRV_JSON_OUT environment variable
	env = append(env, fmt.Sprintf("SRV_JSON_OUT=%s", jsonOutPath))
	// Add SRV_PROTOCOL environment variable (defaults to "http" if empty)
	if protocol == "" {
		protocol = "http"
	}
	env = append(env, fmt.Sprintf("SRV_PROTOCOL=%s", protocol))
	// Add SRV_PORT environment variable
	env = append(env, fmt.Sprintf("SRV_PORT=%s", strconv.Itoa(port)))
	if filesDir == "" {
		filesDir = "/files"
	}
	env = append(env, fmt.Sprintf("SRV_FILES_DIR=%s", filesDir))
	return env
}
