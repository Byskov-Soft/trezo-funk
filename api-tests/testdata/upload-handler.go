package main

import (
	"fmt"
	"os"
)

func main() {
	jsonOutPath := os.Getenv("SRV_JSON_OUT")
	if jsonOutPath == "" {
		fmt.Fprintf(os.Stderr, "SRV_JSON_OUT environment variable is not set\n")
		os.Exit(1)
	}
	if err := os.WriteFile(jsonOutPath, []byte(`{"ok":true}`), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to write output file: %v\n", err)
		os.Exit(1)
	}
}
