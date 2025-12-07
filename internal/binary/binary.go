package binary

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"trezo-funk/internal/utils"
)

// BinaryCheckResult contains comprehensive diagnostic information about a binary.
type BinaryCheckResult struct {
	// File information
	Exists      bool
	Size        int64
	Mode        os.FileMode
	IsExecutable bool
	IsDirectory bool
	
	// ELF validation
	IsELF           bool
	ELFMagicBytes   []byte
	ELFClass        string // "32-bit", "64-bit", "unknown"
	ELFEncoding     string // "little-endian", "big-endian", "unknown"
	ELFVersion      uint8
	ELFOSABI        uint8
	
	// Script detection
	IsScript        bool
	ScriptType      string // "shell", "python", "perl", "ruby", "node", "unknown"
	Shebang         string // The shebang line (e.g., "#!/bin/bash")
	ScriptInterpreter string // Extracted interpreter path from shebang
	ScriptInterpreterExists bool
	
	// Architecture information
	BinaryArchitecture string // From file command
	SystemArchitecture string // From uname -m
	
	// Dependency information
	IsDynamicallyLinked bool
	NeededLibraries     []string
	Interpreter         string
	InterpreterExists   bool
	
	// Tool availability
	FileAvailable   bool
	UnameAvailable  bool
	ReadelfAvailable bool
	LddAvailable    bool
	
	// Warnings and errors
	Warnings []string
	Errors   []string
}

// elfInfo contains ELF validation information extracted from binary data.
type elfInfo struct {
	isELF      bool
	magicBytes []byte
	class      string // "32-bit", "64-bit", "unknown"
	encoding   string // "little-endian", "big-endian", "unknown"
	version    uint8
	osABI      uint8
}

// validateELF checks if binary data is a valid ELF executable and extracts header information.
func validateELF(binaryData []byte) elfInfo {
	info := elfInfo{
		class:    "unknown",
		encoding: "unknown",
	}

	if len(binaryData) < 4 {
		return info
	}

	// Check ELF magic bytes (Linux executables start with 0x7F "ELF")
	info.magicBytes = binaryData[0:4]
	info.isELF = binaryData[0] == 0x7F && binaryData[1] == 'E' && binaryData[2] == 'L' && binaryData[3] == 'F'

	// Read ELF header details if available
	if len(binaryData) >= 64 {
		elfClass := binaryData[4] // 1 = 32-bit, 2 = 64-bit
		elfData := binaryData[5]  // 1 = little-endian, 2 = big-endian
		info.version = binaryData[6]
		info.osABI = binaryData[7]

		if elfClass == 1 {
			info.class = "32-bit"
		} else if elfClass == 2 {
			info.class = "64-bit"
		}

		if elfData == 1 {
			info.encoding = "little-endian"
		} else if elfData == 2 {
			info.encoding = "big-endian"
		}
	}

	return info
}

// scriptInfo contains script detection information extracted from file data.
type scriptInfo struct {
	isScript           bool
	scriptType         string
	shebang            string
	interpreter        string
	interpreterExists  bool
}

// detectScript checks if binary data is a text-based script and extracts shebang information.
func detectScript(fileData []byte) scriptInfo {
	info := scriptInfo{
		scriptType: "unknown",
	}

	// Check for shebang (must start with #!)
	if len(fileData) < 2 {
		return info
	}

	if fileData[0] != '#' || fileData[1] != '!' {
		return info
	}

	info.isScript = true

	// Extract shebang line (up to first newline or 256 bytes, whichever comes first)
	shebangEnd := bytes.IndexByte(fileData, '\n')
	if shebangEnd == -1 {
		shebangEnd = len(fileData)
	}
	if shebangEnd > 256 {
		shebangEnd = 256
	}

	shebangLine := string(fileData[:shebangEnd])
	info.shebang = strings.TrimSpace(shebangLine)

	// Extract interpreter from shebang (e.g., "#!/bin/bash" -> "/bin/bash")
	// Remove "#!" prefix and split by space to get interpreter and args
	interpreterPart := strings.TrimPrefix(info.shebang, "#!")
	interpreterPart = strings.TrimSpace(interpreterPart)
	
	// Split by space to get interpreter path and arguments
	parts := strings.Fields(interpreterPart)
	if len(parts) > 0 {
		info.interpreter = parts[0]
	}

	// Detect script type based on interpreter and arguments
	// Handle special case: /usr/bin/env python3 -> python3 is the actual interpreter
	interpreterLower := strings.ToLower(info.interpreter)
	scriptTypeHint := interpreterLower
	
	// If using env, check the first argument for the actual interpreter
	if strings.Contains(interpreterLower, "env") && len(parts) > 1 {
		scriptTypeHint = strings.ToLower(parts[1])
		// For env, the actual interpreter might be in PATH, so we can't verify existence
		// But we can still detect the script type
		info.interpreter = parts[1] // Use the actual interpreter name for type detection
	}

	switch {
	case strings.Contains(scriptTypeHint, "sh") || strings.Contains(scriptTypeHint, "bash") || strings.Contains(scriptTypeHint, "zsh") || strings.Contains(scriptTypeHint, "dash"):
		info.scriptType = "shell"
		// If we detected from env, restore the full interpreter path for existence check
		if strings.Contains(interpreterLower, "env") && len(parts) > 1 {
			info.interpreter = parts[0] + " " + parts[1] // Keep "env python3" format
		}
	case strings.Contains(scriptTypeHint, "python"):
		info.scriptType = "python"
		// If we detected from env, restore the full interpreter path for existence check
		if strings.Contains(interpreterLower, "env") && len(parts) > 1 {
			info.interpreter = parts[0] + " " + parts[1] // Keep "env python3" format
		}
	case strings.Contains(scriptTypeHint, "perl"):
		info.scriptType = "perl"
		if strings.Contains(interpreterLower, "env") && len(parts) > 1 {
			info.interpreter = parts[0] + " " + parts[1]
		}
	case strings.Contains(scriptTypeHint, "ruby"):
		info.scriptType = "ruby"
		if strings.Contains(interpreterLower, "env") && len(parts) > 1 {
			info.interpreter = parts[0] + " " + parts[1]
		}
	case strings.Contains(scriptTypeHint, "node") || strings.Contains(scriptTypeHint, "nodejs"):
		info.scriptType = "node"
		if strings.Contains(interpreterLower, "env") && len(parts) > 1 {
			info.interpreter = parts[0] + " " + parts[1]
		}
	default:
		info.scriptType = "unknown"
	}

	// Check if interpreter exists
	// For env-based interpreters, we check if env exists (the actual interpreter is resolved at runtime)
	if info.interpreter != "" {
		interpreterPath := info.interpreter
		// If using env, check if env exists (the actual interpreter is resolved via PATH)
		if strings.HasPrefix(interpreterPath, "/usr/bin/env ") || strings.HasPrefix(interpreterPath, "/bin/env ") {
			envPath := strings.Fields(interpreterPath)[0]
			if _, err := os.Stat(envPath); err == nil {
				info.interpreterExists = true
			}
		} else {
			// Direct interpreter path
			if _, err := os.Stat(interpreterPath); err == nil {
				info.interpreterExists = true
			}
		}
	}

	return info
}

// ValidateBinaryInMemory performs validation checks on binary data in memory.
// This is used during deployment when the binary is not yet on the filesystem.
// It only checks what can be validated from the binary data itself.
func ValidateBinaryInMemory(binaryData []byte) {
	if len(binaryData) == 0 {
		utils.Debug("Binary validation: empty binary data")
		return
	}

	elf := validateELF(binaryData)
	script := detectScript(binaryData)
	
	if script.isScript {
		utils.Debug("Binary validation (in-memory): detected %s script, size=%d bytes, shebang=%s", 
			script.scriptType, len(binaryData), script.shebang)
		if script.interpreter != "" {
			if script.interpreterExists {
				utils.Debug("Binary validation (in-memory): script interpreter '%s' exists", script.interpreter)
			} else {
				utils.Warn("Script interpreter '%s' not found - script may fail to execute", script.interpreter)
			}
		}
	} else if len(binaryData) >= 4 {
		utils.Debug("Binary validation (in-memory): size=%d bytes, ELF magic=%v (bytes: %x)", len(binaryData), elf.isELF, elf.magicBytes)
		if !elf.isELF {
			utils.Warn("Binary does not appear to be a valid ELF executable or script (magic bytes: %x)", elf.magicBytes)
		}

		if len(binaryData) >= 64 && elf.isELF {
			utils.Debug("Binary validation (in-memory): ELF class=%s, encoding=%s, version=%d, OS/ABI=%d",
				elf.class, elf.encoding, elf.version, elf.osABI)
		}
	} else {
		utils.Warn("Binary data too small to validate (size: %d bytes)", len(binaryData))
	}
}

// CheckBinary performs comprehensive diagnostics on an executable binary.
// It validates ELF format, checks file integrity, detects architecture,
// analyzes dependencies, and verifies interpreter availability.
// Missing system tools are handled gracefully.
func CheckBinary(binaryPath string) (*BinaryCheckResult, error) {
	result := &BinaryCheckResult{
		NeededLibraries: []string{},
		Warnings:        []string{},
		Errors:          []string{},
	}
	
	// Check if file exists
	if info, err := os.Stat(binaryPath); err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("file does not exist: %v", err))
		utils.Error("Binary check: file does not exist: %s", binaryPath)
		return result, nil
	} else {
		result.Exists = true
		result.Size = info.Size()
		result.Mode = info.Mode()
		result.IsExecutable = info.Mode()&0111 != 0
		result.IsDirectory = info.IsDir()
		
		utils.Debug("Binary check: file exists, size=%d bytes, mode=%s, executable=%v, isDir=%v",
			result.Size, result.Mode, result.IsExecutable, result.IsDirectory)
		
		if result.IsDirectory {
			result.Errors = append(result.Errors, "binary path is a directory, not a file")
		}
	}
	
	// Read file data for ELF validation
	fileData, err := os.ReadFile(binaryPath)
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("failed to read file: %v", err))
		utils.Error("Binary check: failed to read file: %v", err)
		return result, nil
	}
	
	// Detect script first (scripts can be detected even if small)
	script := detectScript(fileData)
	result.IsScript = script.isScript
	result.ScriptType = script.scriptType
	result.Shebang = script.shebang
	result.ScriptInterpreter = script.interpreter
	result.ScriptInterpreterExists = script.interpreterExists

	// Validate ELF format (only if not a script)
	elf := validateELF(fileData)
	result.IsELF = elf.isELF
	result.ELFMagicBytes = elf.magicBytes
	result.ELFClass = elf.class
	result.ELFEncoding = elf.encoding
	result.ELFVersion = elf.version
	result.ELFOSABI = elf.osABI
	
	if script.isScript {
		utils.Debug("Binary check: detected %s script, size=%d bytes, shebang=%s",
			result.ScriptType, len(fileData), result.Shebang)
		if result.ScriptInterpreter != "" {
			if result.ScriptInterpreterExists {
				utils.Debug("Binary check: script interpreter '%s' exists", result.ScriptInterpreter)
			} else {
				result.Errors = append(result.Errors, fmt.Sprintf("script interpreter '%s' not found - script will fail to execute", result.ScriptInterpreter))
				utils.Error("Binary check: Script interpreter '%s' not found - script will fail to execute", result.ScriptInterpreter)
			}
		}
	} else if len(fileData) >= 4 {
		utils.Debug("Binary check: ELF magic=%v (bytes: %x), size=%d bytes",
			result.IsELF, result.ELFMagicBytes, len(fileData))
		
		if !result.IsELF {
			result.Warnings = append(result.Warnings, fmt.Sprintf("file does not appear to be a valid ELF executable or script (magic bytes: %x)", result.ELFMagicBytes))
		}
		
		if len(fileData) >= 64 && result.IsELF {
			// Extract numeric values for logging
			var elfClass, elfData uint8
			if len(fileData) >= 8 {
				elfClass = fileData[4]
				elfData = fileData[5]
			}
			utils.Debug("Binary check: ELF header details: class=%s (%d), encoding=%s (%d), version=%d, OS/ABI=%d",
				result.ELFClass, elfClass, result.ELFEncoding, elfData, result.ELFVersion, result.ELFOSABI)
		}
	} else {
		result.Warnings = append(result.Warnings, fmt.Sprintf("file data too small to validate (size: %d bytes)", len(fileData)))
		utils.Debug("Binary check: file data too small to validate (size: %d bytes)", len(fileData))
	}
	
	// Check tool availability and perform architecture detection
	if fileCmdPath, err := exec.LookPath("file"); err == nil {
		result.FileAvailable = true
		cmd := exec.Command(fileCmdPath, binaryPath)
		output, err := cmd.CombinedOutput()
		if err == nil {
			result.BinaryArchitecture = strings.TrimSpace(string(output))
			utils.Debug("Binary check: file type: %s", result.BinaryArchitecture)
			
			// Check for architecture mismatches
			if strings.Contains(result.BinaryArchitecture, "ARM") || strings.Contains(result.BinaryArchitecture, "aarch64") {
				result.Warnings = append(result.Warnings, "binary appears to be ARM architecture")
			}
			if strings.Contains(result.BinaryArchitecture, "x86-64") || strings.Contains(result.BinaryArchitecture, "amd64") {
				utils.Debug("Binary check: binary is x86-64/amd64 architecture")
			}
		}
	} else {
		utils.Debug("Binary check: file command not available")
	}
	
	// Check system architecture
	if unamePath, err := exec.LookPath("uname"); err == nil {
		result.UnameAvailable = true
		cmd := exec.Command(unamePath, "-m")
		output, err := cmd.CombinedOutput()
		if err == nil {
			result.SystemArchitecture = strings.TrimSpace(string(output))
			utils.Debug("Binary check: container architecture: %s", result.SystemArchitecture)
		}
	} else {
		utils.Debug("Binary check: uname command not available")
	}
	
	// Check binary dependencies using readelf
	if readelfPath, err := exec.LookPath("readelf"); err == nil {
		result.ReadelfAvailable = true
		cmd := exec.Command(readelfPath, "-d", binaryPath)
		output, err := cmd.CombinedOutput()
		if err == nil {
			outputStr := string(output)
			utils.Debug("Binary check: dynamic section (readelf -d):\n%s", outputStr)
			
			// Check for NEEDED libraries
			if strings.Contains(outputStr, "NEEDED") {
				result.IsDynamicallyLinked = true
				utils.Debug("Binary check: binary requires shared libraries (dynamically linked)")
				
				// Extract library names
				lines := strings.Split(outputStr, "\n")
				for _, line := range lines {
					if strings.Contains(line, "NEEDED") {
						trimmed := strings.TrimSpace(line)
						result.NeededLibraries = append(result.NeededLibraries, trimmed)
						utils.Debug("Binary check:   %s", trimmed)
					}
				}
			} else {
				utils.Debug("Binary check: binary appears to be statically linked (no NEEDED entries)")
			}
			
			// Check for interpreter (dynamic linker)
			if strings.Contains(outputStr, "INTERP") {
				lines := strings.Split(outputStr, "\n")
				for _, line := range lines {
					if strings.Contains(line, "INTERP") || strings.Contains(line, "Requesting program interpreter") {
						utils.Debug("Binary check:   %s", strings.TrimSpace(line))
						
						// Extract the interpreter path
						if strings.Contains(line, "[") && strings.Contains(line, "]") {
							start := strings.Index(line, "[")
							end := strings.Index(line, "]")
							if start >= 0 && end > start {
								result.Interpreter = line[start+1 : end]
								utils.Debug("Binary check: binary requires interpreter: %s", result.Interpreter)
								
								// Check if interpreter exists
								if _, err := os.Stat(result.Interpreter); err != nil {
									result.Errors = append(result.Errors, fmt.Sprintf("required interpreter '%s' is MISSING - this will cause 'no such file or directory' errors", result.Interpreter))
									utils.Error("Binary check: Required interpreter '%s' is MISSING - this will cause 'no such file or directory' errors", result.Interpreter)
								} else {
									result.InterpreterExists = true
									utils.Debug("Binary check: required interpreter '%s' exists", result.Interpreter)
								}
							}
						}
					}
				}
			}
		}
	} else {
		utils.Debug("Binary check: readelf command not available in container")
	}
	
	// Fallback to ldd if available
	if lddPath, err := exec.LookPath("ldd"); err == nil {
		result.LddAvailable = true
		cmd := exec.Command(lddPath, binaryPath)
		output, err := cmd.CombinedOutput()
		if err != nil {
			// Exit status 1 usually means statically linked (good)
			// Exit status 127 means ldd not found or binary format issue
			if exitError, ok := err.(*exec.ExitError); ok {
				if exitError.ExitCode() == 1 {
					utils.Debug("Binary check: ldd confirms binary is statically linked (exit code 1)")
				} else {
					utils.Debug("Binary check: ldd check failed with exit code %d: %v", exitError.ExitCode(), err)
				}
			} else {
				utils.Debug("Binary check: ldd check failed: %v", err)
			}
		} else {
			lddOutput := string(output)
			utils.Debug("Binary check: binary dependencies (ldd output):\n%s", lddOutput)
			
			// Check for "not found" in ldd output which indicates missing libraries
			if strings.Contains(lddOutput, "not found") {
				result.Errors = append(result.Errors, "binary has missing shared library dependencies - this will cause 'no such file or directory' errors")
				utils.Error("Binary check: Binary has missing shared library dependencies - this will cause 'no such file or directory' errors")
			}
			
			// Check if it's dynamically linked (has dependencies)
			if strings.Contains(lddOutput, "=>") {
				result.IsDynamicallyLinked = true
				utils.Debug("Binary check: binary is dynamically linked with shared libraries")
			}
		}
	} else {
		utils.Debug("Binary check: ldd command not available")
	}
	
	// Log summary - only show 1-2 lines at info level
	if result.IsScript {
		utils.Info("Binary check: %s script, size=%d bytes", result.ScriptType, result.Size)
		utils.Debug("Binary check summary for %s: Script=%v (type=%s), size=%d, executable=%v, interpreter_exists=%v",
			binaryPath, result.IsScript, result.ScriptType, result.Size, result.IsExecutable, result.ScriptInterpreterExists)
	} else {
		utils.Info("Binary check: ELF executable, size=%d bytes", result.Size)
		utils.Debug("Binary check summary for %s: ELF=%v, size=%d, executable=%v, dynamically_linked=%v, interpreter_exists=%v",
			binaryPath, result.IsELF, result.Size, result.IsExecutable, result.IsDynamicallyLinked, result.InterpreterExists)
	}
	
	return result, nil
}

// EnsureExecutable ensures the binary file has executable permissions.
// If the file is not executable, it sets the executable bit.
// Returns an error if the file does not exist or if setting permissions fails.
func EnsureExecutable(binaryPath string) error {
	info, err := os.Stat(binaryPath)
	if err != nil {
		return fmt.Errorf("binary file does not exist: %s: %w", binaryPath, err)
	}

	if info.Mode()&0111 == 0 {
		// Make it executable
		if err := os.Chmod(binaryPath, info.Mode()|0111); err != nil {
			return fmt.Errorf("failed to make binary executable: %s: %w", binaryPath, err)
		}
		utils.Debug("Made binary executable: %s", binaryPath)
	}

	return nil
}

