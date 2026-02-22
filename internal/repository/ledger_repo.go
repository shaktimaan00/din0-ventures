package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/dinoventures/wallet-service/internal/domain"
)

// ledgerRepo implements LedgerRepository using PostgreSQL.
// The ledger is append-only - entries are never updated or deleted.
type ledgerRepo struct {
	db *sqlx.DB
}

// NewLedgerRepository creates a new ledger repository.
func NewLedgerRepository(db *sqlx.DB) LedgerRepository {
	return &ledgerRepo{db: db}
}

// CreateEntries creates multiple ledger entries in a single batch.
// This is used to atomically create the debit and credit entries for a transaction.
func (r *ledgerRepo) CreateEntries(ctx context.Context, tx *sqlx.Tx, entries []*domain.LedgerEntry) error {
	if len(entries) == 0 {
		return nil
	}

	query := `
		INSERT INTO ledger_entries (
			id, transaction_id, account_id, asset_type_id,
			entry_type, amount, balance_after, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
	`

	for _, entry := range entries {
		if entry.ID == uuid.Nil {
			entry.ID = uuid.New()
		}

		_, err := tx.ExecContext(ctx, query,
			entry.ID,
			entry.TransactionID,
			entry.AccountID,
			entry.AssetTypeID,
			entry.EntryType,
			entry.Amount,
			entry.BalanceAfter,
		)
		if err != nil {
			return fmt.Errorf("failed to create ledger entry: %w", err)
		}
	}

	return nil
}

// GetByTransaction retrieves all ledger entries for a transaction.
func (r *ledgerRepo) GetByTransaction(ctx context.Context, transactionID uuid.UUID) ([]domain.LedgerEntry, error) {
	query := `
		SELECT id, transaction_id, account_id, asset_type_id,
			   entry_type, amount, balance_after, created_at
		FROM ledger_entries 
		WHERE transaction_id = $1
		ORDER BY entry_type
	`

	var entries []domain.LedgerEntry
	err := r.db.SelectContext(ctx, &entries, query, transactionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get ledger entries by transaction: %w", err)
	}

	return entries, nil
}

// GetByAccount retrieves ledger entries for an account with pagination.
func (r *ledgerRepo) GetByAccount(ctx context.Context, accountID uuid.UUID, limit, offset int) ([]domain.LedgerEntryWithDetails, error) {
	pagination := ValidatePagination(limit, offset)

	query := `
		SELECT le.id, le.transaction_id, le.account_id, le.asset_type_id,
			   le.entry_type, le.amount, le.balance_after, le.created_at,
			   a.name as account_name, at.code as asset_code
		FROM ledger_entries le
		JOIN accounts a ON le.account_id = a.id
		JOIN asset_types at ON le.asset_type_id = at.id
		WHERE le.account_id = $1
		ORDER BY le.created_at DESC
		LIMIT $2 OFFSET $3
	`

	var entries []domain.LedgerEntryWithDetails
	err := r.db.SelectContext(ctx, &entries, query, accountID, pagination.Limit, pagination.Offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get ledger entries by account: %w", err)
	}

	return entries, nil
}
