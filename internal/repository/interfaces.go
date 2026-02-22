// Package repository defines the data access interfaces and implementations.
package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"

	"github.com/dinoventures/wallet-service/internal/domain"
)

// AssetTypeRepository defines operations for asset type data access.
type AssetTypeRepository interface {
	// GetByID retrieves an asset type by its ID.
	GetByID(ctx context.Context, id uuid.UUID) (*domain.AssetType, error)

	// GetByCode retrieves an asset type by its unique code.
	GetByCode(ctx context.Context, code string) (*domain.AssetType, error)

	// List retrieves all active asset types.
	List(ctx context.Context) ([]domain.AssetType, error)
}

// AccountRepository defines operations for account data access.
type AccountRepository interface {
	// Create creates a new account. Returns ErrDuplicateExternalID if external_id exists.
	Create(ctx context.Context, account *domain.Account) error

	// GetByID retrieves an account by its ID.
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Account, error)

	// GetByExternalID retrieves an account by its external ID.
	GetByExternalID(ctx context.Context, externalID string) (*domain.Account, error)

	// List retrieves accounts with pagination.
	List(ctx context.Context, limit, offset int) ([]domain.Account, error)

	// GetSystemAccount retrieves a system account by its external ID.
	GetSystemAccount(ctx context.Context, externalID string) (*domain.Account, error)
}

// BalanceRepository defines operations for balance data access.
type BalanceRepository interface {
	// GetByAccountAndAsset retrieves a balance for a specific account and asset type.
	GetByAccountAndAsset(ctx context.Context, accountID, assetTypeID uuid.UUID) (*domain.Balance, error)

	// GetAllByAccount retrieves all balances for an account.
	GetAllByAccount(ctx context.Context, accountID uuid.UUID) ([]domain.BalanceWithAsset, error)

	// Initialize creates a new balance record with zero balance.
	Initialize(ctx context.Context, tx *sqlx.Tx, accountID, assetTypeID uuid.UUID) (*domain.Balance, error)

	// LockForUpdate acquires a row-level lock on balances for the given accounts and asset type.
	// Returns balances in a consistent order to prevent deadlocks.
	LockForUpdate(ctx context.Context, tx *sqlx.Tx, accountIDs []uuid.UUID, assetTypeID uuid.UUID) (map[uuid.UUID]*domain.Balance, error)

	// Update updates a balance within a transaction.
	Update(ctx context.Context, tx *sqlx.Tx, balance *domain.Balance) error

	// Credit adds the specified amount to the balance.
	Credit(ctx context.Context, tx *sqlx.Tx, accountID, assetTypeID uuid.UUID, amount decimal.Decimal) (*domain.Balance, error)

	// Debit subtracts the specified amount from the balance.
	Debit(ctx context.Context, tx *sqlx.Tx, accountID, assetTypeID uuid.UUID, amount decimal.Decimal) (*domain.Balance, error)
}

// TransactionRepository defines operations for transaction data access.
type TransactionRepository interface {
	// Create creates a new transaction. Returns ErrDuplicateIdempotencyKey if key exists.
	Create(ctx context.Context, tx *sqlx.Tx, transaction *domain.Transaction) error

	// GetByID retrieves a transaction by its ID.
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Transaction, error)

	// GetByIdempotencyKey retrieves a transaction by its idempotency key.
	GetByIdempotencyKey(ctx context.Context, idempotencyKey string) (*domain.Transaction, error)

	// UpdateStatus updates the status of a transaction.
	UpdateStatus(ctx context.Context, tx *sqlx.Tx, id uuid.UUID, status domain.TransactionStatus) error

	// ListByAccount retrieves transactions for an account with pagination.
	ListByAccount(ctx context.Context, accountID uuid.UUID, limit, offset int) ([]domain.Transaction, error)
}

// LedgerRepository defines operations for ledger entry data access.
type LedgerRepository interface {
	// CreateEntries creates multiple ledger entries in a single batch.
	CreateEntries(ctx context.Context, tx *sqlx.Tx, entries []*domain.LedgerEntry) error

	// GetByTransaction retrieves all ledger entries for a transaction.
	GetByTransaction(ctx context.Context, transactionID uuid.UUID) ([]domain.LedgerEntry, error)

	// GetByAccount retrieves ledger entries for an account with pagination.
	GetByAccount(ctx context.Context, accountID uuid.UUID, limit, offset int) ([]domain.LedgerEntryWithDetails, error)
}

// Pagination contains pagination parameters.
type Pagination struct {
	Limit  int
	Offset int
}

// DefaultPagination returns default pagination settings.
func DefaultPagination() Pagination {
	return Pagination{Limit: 50, Offset: 0}
}

// ValidatePagination validates and normalizes pagination parameters.
func ValidatePagination(limit, offset int) Pagination {
	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	return Pagination{Limit: limit, Offset: offset}
}
