package utils

import (
	"fmt"
	"os"
)

// BuildCommandEnvironment builds environment variable slice for exec.Cmd.
func BuildCommandEnvironment(envVars map[string]string, jsonOutPath string) []string {
	env := os.Environ() // Start with current environment
	for key, value := range envVars {
		env = append(env, fmt.Sprintf("%s=%s", key, value))
	}
	// Add JSON_OUT environment variable
	env = append(env, fmt.Sprintf("JSON_OUT=%s", jsonOutPath))
	return env
}

