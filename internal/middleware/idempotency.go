package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	// IdempotencyKeyHeader is the HTTP header name for idempotency keys.
	IdempotencyKeyHeader = "Idempotency-Key"
	// IdempotencyKeyMaxLength is the maximum allowed length for idempotency keys.
	IdempotencyKeyMaxLength = 256
	// IdempotencyKeyContextKey is the context key for storing the idempotency key.
	IdempotencyKeyContextKey = "idempotency_key"
)

// RequireIdempotencyKey is middleware that validates the presence and format of the Idempotency-Key header.
// This middleware should be applied to all transaction endpoints that modify state.
func RequireIdempotencyKey() gin.HandlerFunc {
	return func(c *gin.Context) {
		idempotencyKey := c.GetHeader(IdempotencyKeyHeader)

		// Validate presence
		if idempotencyKey == "" {
			c.JSON(http.StatusBadRequest, APIError{
				Code:    "MISSING_IDEMPOTENCY_KEY",
				Message: "Idempotency-Key header is required for this operation",
			})
			c.Abort()
			return
		}

		// Validate length
		if len(idempotencyKey) > IdempotencyKeyMaxLength {
			c.JSON(http.StatusBadRequest, APIError{
				Code:    "INVALID_IDEMPOTENCY_KEY",
				Message: "Idempotency-Key exceeds maximum length of 256 characters",
			})
			c.Abort()
			return
		}

		// Store in context for handlers to use
		c.Set(IdempotencyKeyContextKey, idempotencyKey)

		c.Next()
	}
}

// GetIdempotencyKey extracts the idempotency key from the request context.
// Returns empty string if not found.
func GetIdempotencyKey(c *gin.Context) string {
	if key, exists := c.Get(IdempotencyKeyContextKey); exists {
		if keyStr, ok := key.(string); ok {
			return keyStr
		}
	}
	return ""
}
