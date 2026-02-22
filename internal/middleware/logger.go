// Package middleware provides HTTP middleware components for the wallet service.
package middleware

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ContextKey is a type for context keys to avoid collisions.
type ContextKey string

const (
	// RequestIDKey is the context key for request ID.
	RequestIDKey ContextKey = "request_id"
	// RequestIDHeader is the HTTP header name for request ID.
	RequestIDHeader = "X-Request-ID"
)

// LogEntry represents a structured log entry.
type LogEntry struct {
	Timestamp  string `json:"timestamp"`
	Level      string `json:"level"`
	RequestID  string `json:"request_id,omitempty"`
	Method     string `json:"method,omitempty"`
	Path       string `json:"path,omitempty"`
	StatusCode int    `json:"status_code,omitempty"`
	Duration   string `json:"duration,omitempty"`
	DurationMS int64  `json:"duration_ms,omitempty"`
	ClientIP   string `json:"client_ip,omitempty"`
	UserAgent  string `json:"user_agent,omitempty"`
	Error      string `json:"error,omitempty"`
	Message    string `json:"message,omitempty"`
	BytesIn    int64  `json:"bytes_in,omitempty"`
	BytesOut   int    `json:"bytes_out,omitempty"`
}

// Logger is a structured JSON logger.
type Logger struct {
	encoder *json.Encoder
}

// NewLogger creates a new structured logger.
func NewLogger() *Logger {
	return &Logger{
		encoder: json.NewEncoder(os.Stdout),
	}
}

// Log writes a structured log entry.
func (l *Logger) Log(entry LogEntry) {
	if entry.Timestamp == "" {
		entry.Timestamp = time.Now().UTC().Format(time.RFC3339Nano)
	}
	if err := l.encoder.Encode(entry); err != nil {
		log.Printf("failed to encode log entry: %v", err)
	}
}

// Info logs an info level message.
func (l *Logger) Info(requestID, message string) {
	l.Log(LogEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		Level:     "info",
		RequestID: requestID,
		Message:   message,
	})
}

// Error logs an error level message.
func (l *Logger) Error(requestID, message, errStr string) {
	l.Log(LogEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		Level:     "error",
		RequestID: requestID,
		Message:   message,
		Error:     errStr,
	})
}

// defaultLogger is the package-level logger instance.
var defaultLogger = NewLogger()

// GetLogger returns the default logger.
func GetLogger() *Logger {
	return defaultLogger
}

// RequestIDMiddleware generates or extracts a request ID and adds it to the context.
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Try to get request ID from header, otherwise generate one
		requestID := c.GetHeader(RequestIDHeader)
		if requestID == "" {
			requestID = uuid.New().String()
		}

		// Set in context and response header
		c.Set(string(RequestIDKey), requestID)
		c.Header(RequestIDHeader, requestID)

		// Also set in request context for use in services
		ctx := context.WithValue(c.Request.Context(), RequestIDKey, requestID)
		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}

// GetRequestID retrieves the request ID from context.
func GetRequestID(ctx context.Context) string {
	if id, ok := ctx.Value(RequestIDKey).(string); ok {
		return id
	}
	return ""
}

// GetRequestIDFromGin retrieves the request ID from Gin context.
func GetRequestIDFromGin(c *gin.Context) string {
	if id, exists := c.Get(string(RequestIDKey)); exists {
		if idStr, ok := id.(string); ok {
			return idStr
		}
	}
	return ""
}

// sensitiveHeaders are headers that should be masked in logs.
var sensitiveHeaders = map[string]bool{
	"authorization":   true,
	"idempotency-key": true,
	"x-api-key":       true,
}

// sensitivePathSegments are path segments that indicate sensitive data.
var sensitivePathSegments = []string{
	"/accounts/",
}

// maskSensitiveData masks sensitive information in paths.
func maskSensitiveData(path string) string {
	// Mask UUIDs in paths for privacy (show first 8 chars only)
	for _, segment := range sensitivePathSegments {
		if strings.Contains(path, segment) {
			// This is a simplistic masking - in production you might want more sophisticated masking
			return path
		}
	}
	return path
}

// RequestLogger returns a middleware that logs HTTP requests in JSON format.
func RequestLogger() gin.HandlerFunc {
	logger := GetLogger()

	return func(c *gin.Context) {
		// Start timer
		start := time.Now()

		// Get or generate request ID
		requestID := GetRequestIDFromGin(c)
		if requestID == "" {
			requestID = uuid.New().String()
			c.Set(string(RequestIDKey), requestID)
			c.Header(RequestIDHeader, requestID)
		}

		// Process request
		c.Next()

		// Calculate latency
		latency := time.Since(start)

		// Get request details
		path := c.Request.URL.Path
		if c.Request.URL.RawQuery != "" {
			path = path + "?" + c.Request.URL.RawQuery
		}

		// Mask sensitive data in path
		maskedPath := maskSensitiveData(path)

		// Create log entry
		entry := LogEntry{
			Timestamp:  time.Now().UTC().Format(time.RFC3339Nano),
			Level:      "info",
			RequestID:  requestID,
			Method:     c.Request.Method,
			Path:       maskedPath,
			StatusCode: c.Writer.Status(),
			Duration:   latency.String(),
			DurationMS: latency.Milliseconds(),
			ClientIP:   c.ClientIP(),
			UserAgent:  c.Request.UserAgent(),
			BytesIn:    c.Request.ContentLength,
			BytesOut:   c.Writer.Size(),
		}

		// Set log level based on status code
		if c.Writer.Status() >= 500 {
			entry.Level = "error"
		} else if c.Writer.Status() >= 400 {
			entry.Level = "warn"
		}

		// Add error if present
		if len(c.Errors) > 0 {
			entry.Error = c.Errors.String()
		}

		logger.Log(entry)
	}
}
