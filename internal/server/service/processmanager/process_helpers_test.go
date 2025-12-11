// Mocking strategy:
// - Database: Mocked (using mockProcessManager interface)
// - ProcessRunner: Mocked (using mockProcessRunner interface)

package processmanager

import "testing"

func TestUnitPrepareEnvironmentVariables_NilMap(t *testing.T) {
	result := prepareEnvironmentVariables(nil)
	if result == nil {
		t.Fatal("Expected non-nil map")
	}
	if len(result) != 0 {
		t.Error("Expected empty map for nil input")
	}
}

func TestUnitPrepareEnvironmentVariables_ExistingMap(t *testing.T) {
	envVars := map[string]string{"KEY": "value", "META_TYPE": "process"}
	result := prepareEnvironmentVariables(envVars)
	if result["KEY"] != "value" {
		t.Error("Expected existing key to be preserved")
	}
	if result["META_TYPE"] != "process" {
		t.Error("Expected META_TYPE to be preserved")
	}
	if len(result) != 2 {
		t.Errorf("Expected 2 keys, got %d", len(result))
	}
}


