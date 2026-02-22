package domain

import (
	"errors"
	"fmt"
)

// Sentinel errors for common business rule violations.
// Use errors.Is() to check for these errors.
var (
	// ErrAccountNotFound indicates the requested account does not exist.
	ErrAccountNotFound = errors.New("account not found")

	// ErrAssetTypeNotFound indicates the requested asset type does not exist.
	ErrAssetTypeNotFound = errors.New("asset type not found")

	// ErrBalanceNotFound indicates no balance exists for the account/asset combination.
	ErrBalanceNotFound = errors.New("balance not found")

	// ErrInsufficientFunds indicates the account lacks sufficient balance for the operation.
	ErrInsufficientFunds = errors.New("insufficient funds")

	// ErrInvalidAmount indicates the amount provided is invalid (zero or negative).
	ErrInvalidAmount = errors.New("amount must be positive")

	// ErrDuplicateIdempotencyKey indicates the idempotency key has already been used.
	ErrDuplicateIdempotencyKey = errors.New("duplicate idempotency key")

	// ErrTransactionNotFound indicates the requested transaction does not exist.
	ErrTransactionNotFound = errors.New("transaction not found")

	// ErrTransactionInProgress indicates a transaction is already being processed.
	ErrTransactionInProgress = errors.New("transaction already in progress")

	// ErrConcurrencyConflict indicates a concurrent modification was detected.
	ErrConcurrencyConflict = errors.New("concurrent modification detected")

	// ErrInvalidTransactionType indicates an unsupported transaction type.
	ErrInvalidTransactionType = errors.New("invalid transaction type")

	// ErrAccountTypeMismatch indicates the operation is not allowed for the account type.
	ErrAccountTypeMismatch = errors.New("operation not allowed for this account type")

	// ErrDuplicateExternalID indicates an account with this external ID already exists.
	ErrDuplicateExternalID = errors.New("account with this external ID already exists")
)

// ValidationError represents a validation error on a specific field.
type ValidationError struct {
	Field   string
	Message string
}

// Error implements the error interface.
func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error on %s: %s", e.Field, e.Message)
}

// NewValidationError creates a new validation error.
func NewValidationError(field, message string) *ValidationError {
	return &ValidationError{Field: field, Message: message}
}

// IsValidationError checks if the error is a validation error.
func IsValidationError(err error) bool {
	var ve *ValidationError
	return errors.As(err, &ve)
}

// RepositoryError wraps database errors with additional context.
type RepositoryError struct {
	Operation string
	Entity    string
	Err       error
}

// Error implements the error interface.
func (e *RepositoryError) Error() string {
	return fmt.Sprintf("%s %s failed: %v", e.Operation, e.Entity, e.Err)
}

// Unwrap returns the underlying error.
func (e *RepositoryError) Unwrap() error {
	return e.Err
}

// NewRepositoryError creates a new repository error.
func NewRepositoryError(operation, entity string, err error) *RepositoryError {
	return &RepositoryError{
		Operation: operation,
		Entity:    entity,
		Err:       err,
	}
}

// ServiceError wraps service layer errors with additional context.
type ServiceError struct {
	Service   string
	Operation string
	Err       error
}

// Error implements the error interface.
func (e *ServiceError) Error() string {
	return fmt.Sprintf("%s.%s failed: %v", e.Service, e.Operation, e.Err)
}

// Unwrap returns the underlying error.
func (e *ServiceError) Unwrap() error {
	return e.Err
}

// NewServiceError creates a new service error.
func NewServiceError(service, operation string, err error) *ServiceError {
	return &ServiceError{
		Service:   service,
		Operation: operation,
		Err:       err,
	}
}
