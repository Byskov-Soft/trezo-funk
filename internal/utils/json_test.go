// Mocking strategy:
// - No mocking needed (pure function testing)

package utils

import "testing"

func TestUnitIsValidJSON_ValidJSON(t *testing.T) {
	tests := []struct {
		name string
		json string
	}{
		{"empty object", "{}"},
		{"empty array", "[]"},
		{"simple object", `{"key": "value"}`},
		{"nested object", `{"key": {"nested": "value"}}`},
		{"array of objects", `[{"key": "value1"}, {"key": "value2"}]`},
		{"string value", `{"name": "test"}`},
		{"number value", `{"count": 42}`},
		{"boolean value", `{"active": true}`},
		{"null value", `{"data": null}`},
		{"complex nested", `{"users": [{"id": 1, "name": "Alice"}, {"id": 2, "name": "Bob"}]}`},
		{"with whitespace", `  { "key" : "value" }  `},
		{"with newlines", "{\n  \"key\": \"value\"\n}"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !IsValidJSON(tt.json) {
				t.Errorf("IsValidJSON(%q) = false, want true", tt.json)
			}
		})
	}
}

func TestUnitIsValidJSON_InvalidJSON(t *testing.T) {
	tests := []struct {
		name string
		json string
	}{
		{"empty string", ""},
		{"plain text", "not json"},
		{"missing closing brace", `{"key": "value"`},
		{"missing opening brace", `"key": "value"}`},
		{"trailing comma", `{"key": "value",}`},
		{"unquoted key", `{key: "value"}`},
		{"single quotes", `{'key': 'value'}`},
		{"unclosed string", `{"key": "value}`},
		{"invalid escape", `{"key": "value\z"}`},
		{"just a number", "123"},
		{"just a string", `"hello"`},
		{"just boolean", "true"},
		{"invalid array", `[1, 2, 3,]`},
		{"mismatched brackets", `{"key": [}`},
		{"duplicate keys", `{"key": "value", "key": "value2"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if IsValidJSON(tt.json) {
				t.Errorf("IsValidJSON(%q) = true, want false", tt.json)
			}
		})
	}
}
