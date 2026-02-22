package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// EntryType represents the type of ledger entry.
type EntryType string

// Ledger entry types for double-entry bookkeeping.
const (
	EntryTypeDebit  EntryType = "DEBIT"
	EntryTypeCredit EntryType = "CREDIT"
)

// LedgerEntry represents an immutable entry in the double-entry ledger.
// Each transaction creates exactly two entries: one DEBIT and one CREDIT.
type LedgerEntry struct {
	ID            uuid.UUID       `db:"id" json:"id"`
	TransactionID uuid.UUID       `db:"transaction_id" json:"transaction_id"`
	AccountID     uuid.UUID       `db:"account_id" json:"account_id"`
	AssetTypeID   uuid.UUID       `db:"asset_type_id" json:"asset_type_id"`
	EntryType     EntryType       `db:"entry_type" json:"entry_type"`
	Amount        decimal.Decimal `db:"amount" json:"amount"`
	BalanceAfter  decimal.Decimal `db:"balance_after" json:"balance_after"`
	CreatedAt     time.Time       `db:"created_at" json:"created_at"`
}

// NewDebitEntry creates a new debit ledger entry.
// A DEBIT entry decreases the account balance.
func NewDebitEntry(transactionID, accountID, assetTypeID uuid.UUID, amount, balanceAfter decimal.Decimal) *LedgerEntry {
	return &LedgerEntry{
		ID:            uuid.New(),
		TransactionID: transactionID,
		AccountID:     accountID,
		AssetTypeID:   assetTypeID,
		EntryType:     EntryTypeDebit,
		Amount:        amount,
		BalanceAfter:  balanceAfter,
		CreatedAt:     time.Now(),
	}
}

// NewCreditEntry creates a new credit ledger entry.
// A CREDIT entry increases the account balance.
func NewCreditEntry(transactionID, accountID, assetTypeID uuid.UUID, amount, balanceAfter decimal.Decimal) *LedgerEntry {
	return &LedgerEntry{
		ID:            uuid.New(),
		TransactionID: transactionID,
		AccountID:     accountID,
		AssetTypeID:   assetTypeID,
		EntryType:     EntryTypeCredit,
		Amount:        amount,
		BalanceAfter:  balanceAfter,
		CreatedAt:     time.Now(),
	}
}

// CreateDoubleEntry creates a pair of ledger entries for a transaction.
// Returns the debit entry (source) and credit entry (destination).
func CreateDoubleEntry(
	transactionID uuid.UUID,
	sourceAccountID, destAccountID uuid.UUID,
	assetTypeID uuid.UUID,
	amount decimal.Decimal,
	sourceBalanceAfter, destBalanceAfter decimal.Decimal,
) (*LedgerEntry, *LedgerEntry) {
	debit := NewDebitEntry(transactionID, sourceAccountID, assetTypeID, amount, sourceBalanceAfter)
	credit := NewCreditEntry(transactionID, destAccountID, assetTypeID, amount, destBalanceAfter)
	return debit, credit
}

// LedgerEntryWithDetails contains a ledger entry with associated account and asset info.
type LedgerEntryWithDetails struct {
	LedgerEntry
	AccountName string `db:"account_name" json:"account_name"`
	AssetCode   string `db:"asset_code" json:"asset_code"`
}
