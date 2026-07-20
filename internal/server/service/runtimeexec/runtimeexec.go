package runtimeexec

import (
	"fmt"
	"strings"
)

const (
	// MetaRuntimeKey is the environment key used to select execution runtime.
	MetaRuntimeKey = "META_RUNTIME"

	// RuntimeNative executes the artifact directly.
	RuntimeNative = "native"
	// RuntimeNode executes the artifact via Node.js.
	RuntimeNode = "node"
)

// ResolveRuntimeMode resolves runtime mode from env vars.
// Missing META_RUNTIME defaults to native for backward compatibility.
func ResolveRuntimeMode(envVars map[string]string) (string, error) {
	rawMode := strings.TrimSpace(envVars[MetaRuntimeKey])
	if rawMode == "" {
		return RuntimeNative, nil
	}

	mode := strings.ToLower(rawMode)
	switch mode {
	case RuntimeNative, RuntimeNode:
		return mode, nil
	default:
		return "", fmt.Errorf("%s must be one of: %s, %s (got: %s)", MetaRuntimeKey, RuntimeNative, RuntimeNode, rawMode)
	}
}

// BuildCommand builds executable path and args for the selected runtime mode.
func BuildCommand(runtimeMode string, artifactPath string, inputArg string) (string, []string, error) {
	switch runtimeMode {
	case RuntimeNative:
		if inputArg == "" {
			return artifactPath, []string{}, nil
		}
		return artifactPath, []string{inputArg}, nil
	case RuntimeNode:
		if inputArg == "" {
			return "node", []string{artifactPath}, nil
		}
		return "node", []string{artifactPath, inputArg}, nil
	default:
		return "", nil, fmt.Errorf("unsupported runtime mode: %s", runtimeMode)
	}
}

// RequiresNativeBinaryValidation reports whether artifact compatibility checks
// should enforce native binary requirements for the selected runtime.
func RequiresNativeBinaryValidation(runtimeMode string) bool {
	return runtimeMode == RuntimeNative
}
