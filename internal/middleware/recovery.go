package middleware

import (
	"log"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
)

// Recovery returns a middleware that recovers from panics and returns a 500 error.
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// Log the panic with stack trace
				log.Printf("PANIC RECOVERED: %v\n%s", err, debug.Stack())

				// Return a generic error response
				c.JSON(http.StatusInternalServerError, APIError{
					Code:    "INTERNAL_ERROR",
					Message: "An unexpected error occurred",
				})
				c.Abort()
			}
		}()

		c.Next()
	}
}
