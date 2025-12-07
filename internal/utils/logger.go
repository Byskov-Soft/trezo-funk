package utils

import (
	"log"
	"os"
	"strings"
)

// LogLevel represents the logging level
type LogLevel int

const (
	LogLevelDebug LogLevel = iota
	LogLevelInfo
	LogLevelWarn
	LogLevelError
)

var currentLogLevel LogLevel = LogLevelInfo

// InitLogger initializes the logger with the given log level
func InitLogger(level string) {
	currentLogLevel = parseLogLevel(level)
}

// parseLogLevel parses a string log level into LogLevel enum
func parseLogLevel(level string) LogLevel {
	switch strings.ToLower(level) {
	case "debug":
		return LogLevelDebug
	case "info":
		return LogLevelInfo
	case "warn", "warning":
		return LogLevelWarn
	case "error":
		return LogLevelError
	default:
		return LogLevelInfo // Default to info
	}
}

// Debug logs a message at debug level
func Debug(format string, v ...interface{}) {
	if currentLogLevel <= LogLevelDebug {
		log.Printf("[DEBUG] "+format, v...)
	}
}

// Info logs a message at info level
func Info(format string, v ...interface{}) {
	if currentLogLevel <= LogLevelInfo {
		log.Printf("[INFO] "+format, v...)
	}
}

// Warn logs a message at warn level
func Warn(format string, v ...interface{}) {
	if currentLogLevel <= LogLevelWarn {
		log.Printf("[WARN] "+format, v...)
	}
}

// Error logs a message at error level
func Error(format string, v ...interface{}) {
	if currentLogLevel <= LogLevelError {
		log.Printf("[ERROR] "+format, v...)
	}
}

// GetLogLevelFromEnv gets the log level from LOG_LEVEL environment variable
func GetLogLevelFromEnv() string {
	level := os.Getenv("LOG_LEVEL")
	if level == "" {
		return "info" // Default to info
	}
	return level
}

