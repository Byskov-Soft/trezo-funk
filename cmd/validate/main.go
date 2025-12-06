package main

import (
	"fmt"
	"os"

	"trezo-funk/internal/binary"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <binary-path>\n", os.Args[0])
		os.Exit(1)
	}

	binaryPath := os.Args[1]

	// Perform comprehensive binary validation
	result, err := binary.CheckBinary(binaryPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error validating binary: %v\n", err)
		os.Exit(1)
	}

	// Print validation results
	hasErrors := false
	hasWarnings := false

	// Print errors to stderr
	if len(result.Errors) > 0 {
		hasErrors = true
		fmt.Fprintf(os.Stderr, "Validation errors:\n")
		for _, errMsg := range result.Errors {
			fmt.Fprintf(os.Stderr, "  ERROR: %s\n", errMsg)
		}
	}

	// Print warnings to stderr
	if len(result.Warnings) > 0 {
		hasWarnings = true
		fmt.Fprintf(os.Stderr, "Validation warnings:\n")
		for _, warnMsg := range result.Warnings {
			fmt.Fprintf(os.Stderr, "  WARNING: %s\n", warnMsg)
		}
	}

	// Print summary information
	if result.Exists {
		fmt.Printf("Binary: %s\n", binaryPath)
		fmt.Printf("Size: %d bytes\n", result.Size)
		
		if result.IsScript {
			fmt.Printf("Type: %s script\n", result.ScriptType)
			if result.ScriptInterpreter != "" {
				fmt.Printf("Interpreter: %s", result.ScriptInterpreter)
				if result.ScriptInterpreterExists {
					fmt.Printf(" (exists)\n")
				} else {
					fmt.Printf(" (NOT FOUND)\n")
				}
			}
		} else {
			if result.IsELF {
				fmt.Printf("Type: ELF executable (%s, %s)\n", result.ELFClass, result.ELFEncoding)
			} else {
				fmt.Printf("Type: Unknown format\n")
			}
			
			if result.BinaryArchitecture != "" {
				fmt.Printf("Architecture: %s\n", result.BinaryArchitecture)
			}
			
			if result.IsDynamicallyLinked {
				fmt.Printf("Linking: Dynamically linked\n")
				if len(result.NeededLibraries) > 0 {
					fmt.Printf("Required libraries:\n")
					for _, lib := range result.NeededLibraries {
						fmt.Printf("  %s\n", lib)
					}
				}
			} else {
				fmt.Printf("Linking: Statically linked\n")
			}
			
			if result.Interpreter != "" {
				fmt.Printf("Interpreter: %s", result.Interpreter)
				if result.InterpreterExists {
					fmt.Printf(" (exists)\n")
				} else {
					fmt.Printf(" (NOT FOUND)\n")
				}
			}
		}
	}

	// Exit with appropriate code
	// Exit 0 if valid (no errors), exit 1 if errors found
	// Warnings don't cause failure, but are reported
	if hasErrors {
		fmt.Fprintf(os.Stderr, "\nValidation failed: binary has errors\n")
		os.Exit(1)
	}

	if hasWarnings {
		fmt.Fprintf(os.Stderr, "\nValidation completed with warnings\n")
		os.Exit(0)
	}

	fmt.Printf("\nValidation passed: binary is compatible\n")
	os.Exit(0)
}

