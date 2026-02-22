package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// TransactionType represents the type of financial transaction.
type TransactionType string

// Transaction types supported by the wallet system.
const (
	TransactionTypeTopUp TransactionType = "TOP_UP"
	TransactionTypeBonus TransactionType = "BONUS"
	TransactionTypeSpend TransactionType = "SPEND"
)

// TransactionStatus represents the current status of a transaction.
type TransactionStatus string

// Transaction statuses.
const (
	TransactionStatusPending   TransactionStatus = "PENDING"
	TransactionStatusCompleted TransactionStatus = "COMPLETED"
	TransactionStatusFailed    TransactionStatus = "FAILED"
)

// Transaction represents a financial transaction in the wallet system.
// Each transaction moves assets from a source account to a destination account.
type Transaction struct {
	ID                   uuid.UUID         `db:"id" json:"id"`
	IdempotencyKey       string            `db:"idempotency_key" json:"idempotency_key"`
	TransactionType      TransactionType   `db:"transaction_type" json:"transaction_type"`
	Status               TransactionStatus `db:"status" json:"status"`
	SourceAccountID      uuid.UUID         `db:"source_account_id" json:"source_account_id"`
	DestinationAccountID uuid.UUID         `db:"destination_account_id" json:"destination_account_id"`
	AssetTypeID          uuid.UUID         `db:"asset_type_id" json:"asset_type_id"`
	Amount               decimal.Decimal   `db:"amount" json:"amount"`
	Reference            string            `db:"reference" json:"reference,omitempty"`
	Metadata             json.RawMessage   `db:"metadata" json:"metadata,omitempty"`
	CreatedAt            time.Time         `db:"created_at" json:"created_at"`
	CompletedAt          *time.Time        `db:"completed_at" json:"completed_at,omitempty"`
}

// IsCompleted returns true if the transaction has been completed.
func (t *Transaction) IsCompleted() bool {
	return t.Status == TransactionStatusCompleted
}

// IsFailed returns true if the transaction has failed.
func (t *Transaction) IsFailed() bool {
	return t.Status == TransactionStatusFailed
}

// IsPending returns true if the transaction is still pending.
func (t *Transaction) IsPending() bool {
	return t.Status == TransactionStatusPending
}

// MarkCompleted marks the transaction as completed.
func (t *Transaction) MarkCompleted() {
	now := time.Now()
	t.Status = TransactionStatusCompleted
	t.CompletedAt = &now
}

// MarkFailed marks the transaction as failed.
func (t *Transaction) MarkFailed() {
	now := time.Now()
	t.Status = TransactionStatusFailed
	t.CompletedAt = &now
}

// Validate checks if the transaction has valid data.
func (t *Transaction) Validate() error {
	if t.IdempotencyKey == "" {
		return &ValidationError{Field: "idempotency_key", Message: "idempotency_key is required"}
	}
	if t.Amount.LessThanOrEqual(decimal.Zero) {
		return ErrInvalidAmount
	}
	if t.SourceAccountID == t.DestinationAccountID {
		return &ValidationError{Field: "accounts", Message: "source and destination accounts must be different"}
	}
	return nil
}

// NewTransaction creates a new transaction with the given parameters.
func NewTransaction(
	idempotencyKey string,
	txType TransactionType,
	sourceAccountID, destAccountID, assetTypeID uuid.UUID,
	amount decimal.Decimal,
	reference string,
) *Transaction {
	return &Transaction{
		ID:                   uuid.New(),
		IdempotencyKey:       idempotencyKey,
		TransactionType:      txType,
		Status:               TransactionStatusPending,
		SourceAccountID:      sourceAccountID,
		DestinationAccountID: destAccountID,
		AssetTypeID:          assetTypeID,
		Amount:               amount,
		Reference:            reference,
		CreatedAt:            time.Now(),
	}
}
