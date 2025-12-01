package utils

import (
	"fmt"
	"path/filepath"
	"strconv"
	"time"
)

const FunkCacheDir = "/tmp/trezo-funk"

// GenerateBinaryPath generates the binary cache path from function ID and update time.
func GenerateBinaryPath(functionID int, updatedAt time.Time) string {
	updateTimeStr := strconv.FormatInt(updatedAt.Unix(), 10)
	return filepath.Join(FunkCacheDir, fmt.Sprintf("%d-%s", functionID, updateTimeStr))
}

// GenerateJSONPaths generates input/output JSON file paths with unique IDs.
func GenerateJSONPaths(functionID int, updatedAt time.Time, uniqueID string) (string, string) {
	updateTimeStr := strconv.FormatInt(updatedAt.Unix(), 10)
	jsonPath := filepath.Join(FunkCacheDir, fmt.Sprintf("%d-%s-%s.json", functionID, updateTimeStr, uniqueID))
	jsonOutPath := filepath.Join(FunkCacheDir, fmt.Sprintf("%d-%s-%s.out.json", functionID, updateTimeStr, uniqueID))
	return jsonPath, jsonOutPath
}

// ResolveAbsolutePaths resolves all paths to absolute paths.
func ResolveAbsolutePaths(binaryPath, jsonPath, jsonOutPath string) (string, string, string, error) {
	absBinaryPath, err := filepath.Abs(binaryPath)
	if err != nil {
		return "", "", "", fmt.Errorf("failed to resolve absolute path for binary: %w", err)
	}

	absJSONPath, err := filepath.Abs(jsonPath)
	if err != nil {
		return "", "", "", fmt.Errorf("failed to resolve absolute path for JSON file: %w", err)
	}

	absJSONOutPath, err := filepath.Abs(jsonOutPath)
	if err != nil {
		return "", "", "", fmt.Errorf("failed to resolve absolute path for output JSON file: %w", err)
	}

	return absBinaryPath, absJSONPath, absJSONOutPath, nil
}

