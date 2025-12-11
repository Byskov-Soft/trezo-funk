package utils

import (
	"testing"
)

func TestUnitGenerateUniqueID(t *testing.T) {
	// Generate multiple IDs and verify they're unique
	ids := make(map[string]bool)
	for i := 0; i < 100; i++ {
		id := GenerateUniqueID()
		if ids[id] {
			t.Errorf("Generated duplicate ID: %s", id)
		}
		ids[id] = true

		// Verify ID is not empty
		if id == "" {
			t.Error("Generated empty ID")
		}

		// Verify ID has reasonable length (hex encoded 8 bytes = 16 chars)
		if len(id) < 8 {
			t.Errorf("Generated ID too short: %s (length: %d)", id, len(id))
		}
	}
}

