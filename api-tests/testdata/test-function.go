// Test function for API tests
// This function reads environment variables and a JSON input file,
// then outputs JSON containing both the env vars and the input data.
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// Output represents the JSON structure output by the test function
type Output struct {
	EnvVars           map[string]string `json:"env_vars"`
	Input             interface{}       `json:"input"`
	Status            string            `json:"status"`
	InternalKey       string            `json:"internal_key"` // Removed omitempty to always show if INTERNAL_KEY is injected
	InternalKeyLength int               `json:"internal_key_length"`
}

func main() {
	// Check if JSON file path argument is provided
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <json-file-path>\n", os.Args[0])
		os.Exit(1)
	}

	jsonFilePath := os.Args[1]

	// Read JSON input file
	jsonData, err := os.ReadFile(jsonFilePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to read JSON file: %v\n", err)
		os.Exit(1)
	}

	// Parse JSON input
	var input interface{}
	if err := json.Unmarshal(jsonData, &input); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to parse JSON: %v\n", err)
		os.Exit(1)
	}

	// Read environment variables (look for TEST_* prefix)
	envVars := make(map[string]string)
	for _, env := range os.Environ() {
		// Parse env var (format: KEY=VALUE)
		var key, value string
		for i, ch := range env {
			if ch == '=' {
				key = env[:i]
				value = env[i+1:]
				break
			}
		}
		// Only include TEST_* environment variables
		if len(key) >= 5 && key[:5] == "TEST_" {
			envVars[key] = value
		}
	}

	// Read SRV_INTERNAL_KEY if available
	internalKey := os.Getenv("SRV_INTERNAL_KEY")
	internalKeyLength := 0
	if internalKey != "" {
		internalKeyLength = len(internalKey)
	} else {
		// Log to stderr if SRV_INTERNAL_KEY is missing (for debugging)
		fmt.Fprintf(os.Stderr, "WARNING: SRV_INTERNAL_KEY environment variable is not set\n")
	}

	// Create output structure
	// Note: InternalKey uses omitempty, so it will be omitted if empty
	// This is intentional - we want to see if INTERNAL_KEY is actually injected
	output := Output{
		EnvVars:           envVars,
		Input:             input,
		Status:            "success",
		InternalKey:       internalKey,
		InternalKeyLength: internalKeyLength,
	}

	// Marshal to JSON
	outputJSON, err := json.Marshal(output)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to marshal output: %v\n", err)
		os.Exit(1)
	}

	// Write output to file specified in SRV_JSON_OUT environment variable
	jsonOutPath := os.Getenv("SRV_JSON_OUT")
	if jsonOutPath == "" {
		fmt.Fprintf(os.Stderr, "SRV_JSON_OUT environment variable is not set\n")
		os.Exit(1)
	}

	if err := os.WriteFile(jsonOutPath, outputJSON, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to write output file: %v\n", err)
		os.Exit(1)
	}
}
