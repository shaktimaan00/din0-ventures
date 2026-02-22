package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	"github.com/dinoventures/wallet-service/internal/domain"
)

// transactionRepo implements TransactionRepository using PostgreSQL.
type transactionRepo struct {
	db *sqlx.DB
}

// NewTransactionRepository creates a new transaction repository.
func NewTransactionRepository(db *sqlx.DB) TransactionRepository {
	return &transactionRepo{db: db}
}

// Create creates a new transaction. Returns ErrDuplicateIdempotencyKey if key exists.
func (r *transactionRepo) Create(ctx context.Context, tx *sqlx.Tx, transaction *domain.Transaction) error {
	if transaction.ID == uuid.Nil {
		transaction.ID = uuid.New()
	}

	// Ensure metadata is valid JSON (default to empty object)
	metadata := transaction.Metadata
	if len(metadata) == 0 {
		metadata = json.RawMessage("{}")
	}

	query := `
		INSERT INTO transactions (
			id, idempotency_key, transaction_type, status,
			source_account_id, destination_account_id, asset_type_id,
			amount, reference, metadata, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NOW())
		RETURNING created_at
	`

	err := tx.QueryRowContext(ctx, query,
		transaction.ID,
		transaction.IdempotencyKey,
		transaction.TransactionType,
		transaction.Status,
		transaction.SourceAccountID,
		transaction.DestinationAccountID,
		transaction.AssetTypeID,
		transaction.Amount,
		transaction.Reference,
		metadata,
	).Scan(&transaction.CreatedAt)

	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" { // unique_violation
				return domain.ErrDuplicateIdempotencyKey
			}
		}
		return fmt.Errorf("failed to create transaction: %w", err)
	}

	return nil
}

// GetByID retrieves a transaction by its ID.
func (r *transactionRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Transaction, error) {
	query := `
		SELECT id, idempotency_key, transaction_type, status,
			   source_account_id, destination_account_id, asset_type_id,
			   amount, reference, metadata, created_at, completed_at
		FROM transactions 
		WHERE id = $1
	`

	transaction := &domain.Transaction{}
	err := r.db.GetContext(ctx, transaction, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrTransactionNotFound
		}
		return nil, fmt.Errorf("failed to get transaction by ID: %w", err)
	}

	return transaction, nil
}

// GetByIdempotencyKey retrieves a transaction by its idempotency key.
func (r *transactionRepo) GetByIdempotencyKey(ctx context.Context, idempotencyKey string) (*domain.Transaction, error) {
	query := `
		SELECT id, idempotency_key, transaction_type, status,
			   source_account_id, destination_account_id, asset_type_id,
			   amount, reference, metadata, created_at, completed_at
		FROM transactions 
		WHERE idempotency_key = $1
	`

	transaction := &domain.Transaction{}
	err := r.db.GetContext(ctx, transaction, query, idempotencyKey)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrTransactionNotFound
		}
		return nil, fmt.Errorf("failed to get transaction by idempotency key: %w", err)
	}

	return transaction, nil
}

// UpdateStatus updates the status of a transaction.
func (r *transactionRepo) UpdateStatus(ctx context.Context, tx *sqlx.Tx, id uuid.UUID, status domain.TransactionStatus) error {
	var query string
	if status == domain.TransactionStatusCompleted || status == domain.TransactionStatusFailed {
		query = `UPDATE transactions SET status = $1, completed_at = NOW() WHERE id = $2`
	} else {
		query = `UPDATE transactions SET status = $1 WHERE id = $2`
	}

	result, err := tx.ExecContext(ctx, query, status, id)
	if err != nil {
		return fmt.Errorf("failed to update transaction status: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check rows affected: %w", err)
	}
	if rows == 0 {
		return domain.ErrTransactionNotFound
	}

	return nil
}

// ListByAccount retrieves transactions for an account with pagination.
func (r *transactionRepo) ListByAccount(ctx context.Context, accountID uuid.UUID, limit, offset int) ([]domain.Transaction, error) {
	pagination := ValidatePagination(limit, offset)

	query := `
		SELECT id, idempotency_key, transaction_type, status,
			   source_account_id, destination_account_id, asset_type_id,
			   amount, reference, metadata, created_at, completed_at
		FROM transactions 
		WHERE source_account_id = $1 OR destination_account_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	var transactions []domain.Transaction
	err := r.db.SelectContext(ctx, &transactions, query, accountID, pagination.Limit, pagination.Offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list transactions: %w", err)
	}

	return transactions, nil
}
