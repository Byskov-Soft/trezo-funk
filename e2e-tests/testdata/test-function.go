// Test function for e2e tests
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
	EnvVars map[string]string `json:"env_vars"`
	Input   interface{}       `json:"input"`
	Status  string            `json:"status"`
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

	// Create output structure
	output := Output{
		EnvVars: envVars,
		Input:   input,
		Status:  "success",
	}

	// Marshal to JSON
	outputJSON, err := json.Marshal(output)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to marshal output: %v\n", err)
		os.Exit(1)
	}

	// Write output to file specified in JSON_OUT environment variable
	jsonOutPath := os.Getenv("JSON_OUT")
	if jsonOutPath == "" {
		fmt.Fprintf(os.Stderr, "JSON_OUT environment variable is not set\n")
		os.Exit(1)
	}

	if err := os.WriteFile(jsonOutPath, outputJSON, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to write output file: %v\n", err)
		os.Exit(1)
	}
}

