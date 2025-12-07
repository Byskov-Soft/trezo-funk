// Mocking strategy:
// - Database: Mocked (using mockProcessManager interface)
// - ProcessRunner: Mocked (using mockProcessRunner interface)

package processmanager

import "testing"

func TestPrepareEnvironmentVariables_NilMap(t *testing.T) {
	result := prepareEnvironmentVariables(nil)
	if result == nil {
		t.Fatal("Expected non-nil map")
	}
	if result["PROCESS"] != "true" {
		t.Error("Expected PROCESS=true")
	}
}

func TestPrepareEnvironmentVariables_ExistingMap(t *testing.T) {
	envVars := map[string]string{"KEY": "value"}
	result := prepareEnvironmentVariables(envVars)
	if result["PROCESS"] != "true" {
		t.Error("Expected PROCESS=true")
	}
	if result["KEY"] != "value" {
		t.Error("Expected existing key to be preserved")
	}
}


