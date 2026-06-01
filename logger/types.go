package logger

import (
	"time"
)

// LogLevel represents the severity level of the log
type LogLevel string

const (
	// Log levels
	DEBUG   LogLevel = "debug"
	INFO    LogLevel = "info"
	WARNING LogLevel = "warning"
	ERROR   LogLevel = "error"
	FATAL   LogLevel = "fatal"

	// RequestIDHeader is the header key for tracking request IDs
	RequestIDHeader = "X-Request-ID"
)

// Config represents logger configuration
type Config struct {
	Environment string   // dev, staging, prod
	LogLevel    LogLevel // minimum level to log
	FilePath    string   // optional file path for logs
}

// ContextFields represents context fields for logging
type ContextFields struct {
	UserRole      string
	AccountID     string
	TransactionID string
	RequestID     string
	Route         string
	IPAddress     string
	Action        string
	Duration      time.Duration
	StatusCode    int
	ErrorDetail   string
}
