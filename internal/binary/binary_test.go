// Mocking strategy:
// - File operations: Real (actual file system operations)
// - System tools: Real (uses actual file, uname, readelf, ldd commands if available)

package binary

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// createTestELFBinary creates a minimal valid ELF binary for testing.
// This is a simple approach - in a real scenario, you might compile a small Go program.
func createTestELFBinary(t *testing.T, dir string) string {
	// Create a minimal ELF header (64-bit, little-endian)
	elfHeader := []byte{
		0x7F, 'E', 'L', 'F', // ELF magic
		0x02, // 64-bit
		0x01, // little-endian
		0x01, // version
		0x00, // OS/ABI (System V)
	}
	
	// Pad to minimum ELF header size (64 bytes for 64-bit)
	for len(elfHeader) < 64 {
		elfHeader = append(elfHeader, 0x00)
	}
	
	binaryPath := filepath.Join(dir, "test-binary")
	if err := os.WriteFile(binaryPath, elfHeader, 0755); err != nil {
		t.Fatalf("Failed to create test binary: %v", err)
	}
	
	return binaryPath
}

// createInvalidBinary creates a file that is not a valid ELF binary.
func createInvalidBinary(t *testing.T, dir string) string {
	binaryPath := filepath.Join(dir, "invalid-binary")
	invalidData := []byte{0x00, 0x01, 0x02, 0x03, 0x04}
	if err := os.WriteFile(binaryPath, invalidData, 0755); err != nil {
		t.Fatalf("Failed to create invalid binary: %v", err)
	}
	return binaryPath
}

// createEmptyFile creates an empty file.
func createEmptyFile(t *testing.T, dir string) string {
	binaryPath := filepath.Join(dir, "empty-file")
	if err := os.WriteFile(binaryPath, []byte{}, 0755); err != nil {
		t.Fatalf("Failed to create empty file: %v", err)
	}
	return binaryPath
}

func TestUnitCheckBinary_ValidELF(t *testing.T) {
	tmpDir := t.TempDir()
	binaryPath := createTestELFBinary(t, tmpDir)
	
	result, err := CheckBinary(binaryPath)
	if err != nil {
		t.Fatalf("CheckBinary returned error: %v", err)
	}
	
	if !result.Exists {
		t.Error("Expected file to exist")
	}
	
	if !result.IsELF {
		t.Error("Expected binary to be recognized as ELF")
	}
	
	if len(result.ELFMagicBytes) != 4 {
		t.Errorf("Expected ELF magic bytes length 4, got %d", len(result.ELFMagicBytes))
	}
	
	if result.ELFMagicBytes[0] != 0x7F || result.ELFMagicBytes[1] != 'E' ||
		result.ELFMagicBytes[2] != 'L' || result.ELFMagicBytes[3] != 'F' {
		t.Errorf("Expected ELF magic bytes 0x7F 'E' 'L' 'F', got %x", result.ELFMagicBytes)
	}
	
	if result.ELFClass != "64-bit" {
		t.Errorf("Expected ELF class '64-bit', got '%s'", result.ELFClass)
	}
	
	if result.ELFEncoding != "little-endian" {
		t.Errorf("Expected ELF encoding 'little-endian', got '%s'", result.ELFEncoding)
	}
	
	if result.Size == 0 {
		t.Error("Expected file size to be greater than 0")
	}
}

func TestUnitCheckBinary_InvalidBinary(t *testing.T) {
	tmpDir := t.TempDir()
	binaryPath := createInvalidBinary(t, tmpDir)
	
	result, err := CheckBinary(binaryPath)
	if err != nil {
		t.Fatalf("CheckBinary returned error: %v", err)
	}
	
	if !result.Exists {
		t.Error("Expected file to exist")
	}
	
	if result.IsELF {
		t.Error("Expected binary to NOT be recognized as ELF")
	}
	
	if len(result.Warnings) == 0 {
		t.Error("Expected at least one warning for invalid ELF binary")
	}
}

func TestUnitCheckBinary_EmptyFile(t *testing.T) {
	tmpDir := t.TempDir()
	binaryPath := createEmptyFile(t, tmpDir)
	
	result, err := CheckBinary(binaryPath)
	if err != nil {
		t.Fatalf("CheckBinary returned error: %v", err)
	}
	
	if !result.Exists {
		t.Error("Expected file to exist")
	}
	
	if result.IsELF {
		t.Error("Expected empty file to NOT be recognized as ELF")
	}
	
	if len(result.Warnings) == 0 {
		t.Error("Expected at least one warning for file too small")
	}
}

func TestUnitCheckBinary_NonExistentFile(t *testing.T) {
	tmpDir := t.TempDir()
	nonExistentPath := filepath.Join(tmpDir, "does-not-exist")
	
	result, err := CheckBinary(nonExistentPath)
	if err != nil {
		t.Fatalf("CheckBinary returned error: %v", err)
	}
	
	if result.Exists {
		t.Error("Expected file to not exist")
	}
	
	if len(result.Errors) == 0 {
		t.Error("Expected at least one error for non-existent file")
	}
}

func TestUnitCheckBinary_FilePermissions(t *testing.T) {
	tmpDir := t.TempDir()
	binaryPath := createTestELFBinary(t, tmpDir)
	
	// Test with executable permissions
	result, err := CheckBinary(binaryPath)
	if err != nil {
		t.Fatalf("CheckBinary returned error: %v", err)
	}
	
	if !result.IsExecutable {
		t.Error("Expected binary to be executable")
	}
	
	// Test with non-executable permissions
	if err := os.Chmod(binaryPath, 0644); err != nil {
		t.Fatalf("Failed to change file permissions: %v", err)
	}
	
	result2, err := CheckBinary(binaryPath)
	if err != nil {
		t.Fatalf("CheckBinary returned error: %v", err)
	}
	
	if result2.IsExecutable {
		t.Error("Expected binary to NOT be executable after chmod")
	}
}

func TestUnitCheckBinary_Directory(t *testing.T) {
	tmpDir := t.TempDir()
	
	result, err := CheckBinary(tmpDir)
	if err != nil {
		t.Fatalf("CheckBinary returned error: %v", err)
	}
	
	if !result.Exists {
		t.Error("Expected directory to exist")
	}
	
	if !result.IsDirectory {
		t.Error("Expected path to be recognized as directory")
	}
	
	if len(result.Errors) == 0 {
		t.Error("Expected at least one error for directory path")
	}
}

func TestUnitCheckBinary_GracefulToolHandling(t *testing.T) {
	tmpDir := t.TempDir()
	binaryPath := createTestELFBinary(t, tmpDir)
	
	result, err := CheckBinary(binaryPath)
	if err != nil {
		t.Fatalf("CheckBinary returned error: %v", err)
	}
	
	// CheckBinary should not fail even if tools are missing
	// It should gracefully handle missing tools and continue with available checks
	// CheckBinary always returns a non-nil result, so we can safely use it
	if !result.Exists {
		t.Error("Expected file to exist")
	}
}

func TestUnitCheckBinary_ArchitectureDetection(t *testing.T) {
	tmpDir := t.TempDir()
	binaryPath := createTestELFBinary(t, tmpDir)
	
	result, err := CheckBinary(binaryPath)
	if err != nil {
		t.Fatalf("CheckBinary returned error: %v", err)
	}
	
	// Architecture detection depends on system tools being available
	// We just verify the function handles both cases gracefully
	if result.FileAvailable {
		// If file command is available, we should have attempted detection
		// (may or may not have succeeded depending on the binary)
		t.Logf("File command available, binary architecture: %s", result.BinaryArchitecture)
	} else {
		t.Log("File command not available (expected in some environments)")
	}
	
	if result.UnameAvailable {
		// If uname is available, we should have system architecture
		t.Logf("Uname command available, system architecture: %s", result.SystemArchitecture)
	} else {
		t.Log("Uname command not available (expected in some environments)")
	}
}

func TestUnitCheckBinary_DependencyAnalysis(t *testing.T) {
	tmpDir := t.TempDir()
	binaryPath := createTestELFBinary(t, tmpDir)
	
	result, err := CheckBinary(binaryPath)
	if err != nil {
		t.Fatalf("CheckBinary returned error: %v", err)
	}
	
	// Dependency analysis depends on system tools being available
	// We just verify the function handles both cases gracefully
	if result.ReadelfAvailable {
		t.Log("Readelf command available")
		// The binary we create is minimal and may not have dynamic section
		// So we just verify the check completed
	} else {
		t.Log("Readelf command not available (expected in some environments)")
	}
	
	if result.LddAvailable {
		t.Log("Ldd command available")
	} else {
		t.Log("Ldd command not available (expected in some environments)")
	}
	
	// Verify result structure is valid regardless of tool availability
	if result.NeededLibraries == nil {
		t.Error("Expected NeededLibraries to be initialized (even if empty)")
	}
}

func TestUnitCheckBinary_ShellScript(t *testing.T) {
	tmpDir := t.TempDir()
	scriptPath := filepath.Join(tmpDir, "test-script.sh")
	scriptContent := "#!/bin/bash\necho 'Hello World'\n"
	if err := os.WriteFile(scriptPath, []byte(scriptContent), 0755); err != nil {
		t.Fatalf("Failed to create test script: %v", err)
	}
	
	result, err := CheckBinary(scriptPath)
	if err != nil {
		t.Fatalf("CheckBinary returned error: %v", err)
	}
	
	if !result.Exists {
		t.Error("Expected file to exist")
	}
	
	if !result.IsScript {
		t.Error("Expected file to be detected as script")
	}
	
	if result.ScriptType != "shell" {
		t.Errorf("Expected script type 'shell', got '%s'", result.ScriptType)
	}
	
	if !strings.HasPrefix(result.Shebang, "#!/bin/bash") {
		t.Errorf("Expected shebang to start with '#!/bin/bash', got '%s'", result.Shebang)
	}
	
	if result.IsELF {
		t.Error("Expected script to NOT be recognized as ELF")
	}
}

func TestUnitCheckBinary_PythonScript(t *testing.T) {
	tmpDir := t.TempDir()
	scriptPath := filepath.Join(tmpDir, "test-script.py")
	scriptContent := "#!/usr/bin/env python3\nprint('Hello World')\n"
	if err := os.WriteFile(scriptPath, []byte(scriptContent), 0755); err != nil {
		t.Fatalf("Failed to create test script: %v", err)
	}
	
	result, err := CheckBinary(scriptPath)
	if err != nil {
		t.Fatalf("CheckBinary returned error: %v", err)
	}
	
	if !result.IsScript {
		t.Error("Expected file to be detected as script")
	}
	
	if result.ScriptType != "python" {
		t.Errorf("Expected script type 'python', got '%s'", result.ScriptType)
	}
	
	if !strings.Contains(result.Shebang, "python") {
		t.Errorf("Expected shebang to contain 'python', got '%s'", result.Shebang)
	}
}

func TestUnitCheckBinary_InvalidScript(t *testing.T) {
	tmpDir := t.TempDir()
	scriptPath := filepath.Join(tmpDir, "invalid-script.sh")
	// Missing shebang
	scriptContent := "echo 'Hello World'\n"
	if err := os.WriteFile(scriptPath, []byte(scriptContent), 0755); err != nil {
		t.Fatalf("Failed to create test script: %v", err)
	}
	
	result, err := CheckBinary(scriptPath)
	if err != nil {
		t.Fatalf("CheckBinary returned error: %v", err)
	}
	
	if result.IsScript {
		t.Error("Expected file without shebang to NOT be detected as script")
	}
}

func TestUnitValidateBinaryInMemory_ShellScript(t *testing.T) {
	scriptContent := []byte("#!/bin/bash\necho 'Hello World'\n")
	
	// This should not panic and should detect the script
	ValidateBinaryInMemory(scriptContent)
	
	// We can't easily test the logging output, but we can verify it doesn't crash
	// The function logs warnings/errors but doesn't return anything
}

func TestUnitValidateBinaryInMemory_PythonScript(t *testing.T) {
	scriptContent := []byte("#!/usr/bin/env python3\nprint('Hello')\n")
	
	// This should not panic and should detect the script
	ValidateBinaryInMemory(scriptContent)
}

func TestUnitEnsureExecutable(t *testing.T) {
	tmpDir := t.TempDir()
	binaryPath := createTestELFBinary(t, tmpDir)
	
	// Test with already executable file
	if err := EnsureExecutable(binaryPath); err != nil {
		t.Fatalf("EnsureExecutable returned error for already executable file: %v", err)
	}
	
	// Make file non-executable
	if err := os.Chmod(binaryPath, 0644); err != nil {
		t.Fatalf("Failed to change file permissions: %v", err)
	}
	
	// Ensure it becomes executable
	if err := EnsureExecutable(binaryPath); err != nil {
		t.Fatalf("EnsureExecutable returned error: %v", err)
	}
	
	// Verify it's executable
	info, err := os.Stat(binaryPath)
	if err != nil {
		t.Fatalf("Failed to stat file: %v", err)
	}
	
	if info.Mode()&0111 == 0 {
		t.Error("Expected file to be executable after EnsureExecutable")
	}
}

func TestUnitEnsureExecutable_NonExistentFile(t *testing.T) {
	tmpDir := t.TempDir()
	nonExistentPath := filepath.Join(tmpDir, "does-not-exist")
	
	err := EnsureExecutable(nonExistentPath)
	if err == nil {
		t.Error("Expected error for non-existent file")
	}
}

