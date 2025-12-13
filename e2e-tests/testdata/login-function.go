// Simple login function for E2E tests
// Returns {"login":"success"} as required
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// LoginResponse represents the login response structure
type LoginResponse struct {
	Login  string `json:"login"`
	UserID string `json:"user_id"`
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

	// Parse input JSON to get credentials
	var inputData struct {
		Data struct {
			Username string `json:"username"`
			Password string `json:"password"`
		} `json:"data"`
	}
	if err := json.Unmarshal(jsonData, &inputData); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to parse input JSON: %v\n", err)
		os.Exit(1)
	}

	// Check if we should force a failure (for testing)
	forceFailure := os.Getenv("LOGIN_FORCE_FAILURE") == "true"
	
	var response LoginResponse
	if forceFailure {
		// Force failure for testing
		response = LoginResponse{
			Login:  "failure",
			UserID: "",
		}
	} else {
		// Always return success (for E2E tests)
		response = LoginResponse{
			Login:  "success",
			UserID: "testuser",
		}
	}

	// Marshal to JSON
	outputJSON, err := json.Marshal(response)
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
