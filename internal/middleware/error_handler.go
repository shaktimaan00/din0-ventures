// Package middleware provides HTTP middleware for the wallet service.
package middleware

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/dinoventures/wallet-service/internal/domain"
)

// APIError represents a standardized API error response.
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

// ErrorHandler is middleware that catches errors set in the context and returns appropriate responses.
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// Check if there are any errors
		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err
			handleError(c, err)
		}
	}
}

// handleError maps domain errors to HTTP responses.
func handleError(c *gin.Context, err error) {
	var statusCode int
	var apiError APIError

	switch {
	case errors.Is(err, domain.ErrAccountNotFound):
		statusCode = http.StatusNotFound
		apiError = APIError{
			Code:    "ACCOUNT_NOT_FOUND",
			Message: "The specified account was not found",
		}

	case errors.Is(err, domain.ErrAssetTypeNotFound):
		statusCode = http.StatusNotFound
		apiError = APIError{
			Code:    "ASSET_TYPE_NOT_FOUND",
			Message: "The specified asset type was not found",
		}

	case errors.Is(err, domain.ErrBalanceNotFound):
		statusCode = http.StatusNotFound
		apiError = APIError{
			Code:    "BALANCE_NOT_FOUND",
			Message: "Balance not found for this account and asset type",
		}

	case errors.Is(err, domain.ErrTransactionNotFound):
		statusCode = http.StatusNotFound
		apiError = APIError{
			Code:    "TRANSACTION_NOT_FOUND",
			Message: "The specified transaction was not found",
		}

	case errors.Is(err, domain.ErrInsufficientFunds):
		statusCode = http.StatusPaymentRequired
		apiError = APIError{
			Code:    "INSUFFICIENT_FUNDS",
			Message: "Insufficient funds for this transaction",
		}

	case errors.Is(err, domain.ErrInvalidAmount):
		statusCode = http.StatusBadRequest
		apiError = APIError{
			Code:    "INVALID_AMOUNT",
			Message: "Amount must be a positive value",
		}

	case errors.Is(err, domain.ErrDuplicateIdempotencyKey):
		statusCode = http.StatusConflict
		apiError = APIError{
			Code:    "DUPLICATE_IDEMPOTENCY_KEY",
			Message: "A transaction with this idempotency key already exists",
		}

	case errors.Is(err, domain.ErrTransactionInProgress):
		statusCode = http.StatusConflict
		apiError = APIError{
			Code:    "TRANSACTION_IN_PROGRESS",
			Message: "A transaction with this idempotency key is already in progress",
		}

	case errors.Is(err, domain.ErrConcurrencyConflict):
		statusCode = http.StatusConflict
		apiError = APIError{
			Code:    "CONCURRENCY_CONFLICT",
			Message: "A concurrent modification was detected. Please retry",
		}

	case errors.Is(err, domain.ErrDuplicateExternalID):
		statusCode = http.StatusConflict
		apiError = APIError{
			Code:    "DUPLICATE_EXTERNAL_ID",
			Message: "An account with this external ID already exists",
		}

	case errors.Is(err, domain.ErrAccountTypeMismatch):
		statusCode = http.StatusBadRequest
		apiError = APIError{
			Code:    "ACCOUNT_TYPE_MISMATCH",
			Message: "This operation is not allowed for this account type",
		}

	default:
		// Check for validation errors
		var validationErr *domain.ValidationError
		if errors.As(err, &validationErr) {
			statusCode = http.StatusBadRequest
			apiError = APIError{
				Code:    "VALIDATION_ERROR",
				Message: validationErr.Error(),
				Details: map[string]string{
					"field": validationErr.Field,
				},
			}
		} else {
			// Unknown error - log it and return generic error
			log.Printf("Unhandled error: %v", err)
			statusCode = http.StatusInternalServerError
			apiError = APIError{
				Code:    "INTERNAL_ERROR",
				Message: "An unexpected error occurred",
			}
		}
	}

	c.JSON(statusCode, apiError)
}

// RespondWithError is a helper to respond with an error from handlers.
func RespondWithError(c *gin.Context, err error) {
	handleError(c, err)
	c.Abort()
}
