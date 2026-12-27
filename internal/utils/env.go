package utils

import (
	"fmt"
	"os"
	"strconv"
)

// inheritedEnvVars are the only server variables that deployed functions and processes receive.
// Everything else in the server's environment, such as its secrets, is withheld.
var inheritedEnvVars = [...]string{
	"PATH", "HOME", "TZ", "TMPDIR", "LANG",
	"SSL_CERT_FILE", "SSL_CERT_DIR",
	"HTTP_PROXY", "HTTPS_PROXY", "NO_PROXY",
	"http_proxy", "https_proxy", "no_proxy",
}

// BuildDeployedEnvironment returns the environment for deployed code: the allowed server
// variables, then envVars, which override them. The result is never nil, because exec.Cmd
// passes the whole server environment to a child whose Env is nil.
func BuildDeployedEnvironment(envVars map[string]string) []string {
	env := make([]string, 0, len(inheritedEnvVars)+len(envVars))
	for _, name := range inheritedEnvVars {
		if value, ok := os.LookupEnv(name); ok {
			env = append(env, name+"="+value)
		}
	}
	for key, value := range envVars {
		env = append(env, key+"="+value)
	}
	return env
}

// BuildCommandEnvironment builds environment variable slice for exec.Cmd.
// It adds server-provided environment variables with SRV_ prefix.
func BuildCommandEnvironment(envVars map[string]string, jsonOutPath string, protocol string, port int, filesDir string) []string {
	env := BuildDeployedEnvironment(envVars)
	// Add SRV_JSON_OUT environment variable
	env = append(env, fmt.Sprintf("SRV_JSON_OUT=%s", jsonOutPath))
	// Add SRV_PROTOCOL environment variable (defaults to "http" if empty)
	if protocol == "" {
		protocol = "http"
	}
	env = append(env, fmt.Sprintf("SRV_PROTOCOL=%s", protocol))
	// Add SRV_PORT environment variable
	env = append(env, fmt.Sprintf("SRV_PORT=%s", strconv.Itoa(port)))
	if filesDir == "" {
		filesDir = "/files"
	}
	env = append(env, fmt.Sprintf("SRV_FILES_DIR=%s", filesDir))
	return env
}
