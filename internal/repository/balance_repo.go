package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/shopspring/decimal"

	"github.com/dinoventures/wallet-service/internal/domain"
)

// balanceRepo implements BalanceRepository using PostgreSQL.
type balanceRepo struct {
	db *sqlx.DB
}

// NewBalanceRepository creates a new balance repository.
func NewBalanceRepository(db *sqlx.DB) BalanceRepository {
	return &balanceRepo{db: db}
}

// GetByAccountAndAsset retrieves a balance for a specific account and asset type.
func (r *balanceRepo) GetByAccountAndAsset(ctx context.Context, accountID, assetTypeID uuid.UUID) (*domain.Balance, error) {
	query := `
		SELECT id, account_id, asset_type_id, available_balance, version, updated_at
		FROM balances 
		WHERE account_id = $1 AND asset_type_id = $2
	`

	balance := &domain.Balance{}
	err := r.db.GetContext(ctx, balance, query, accountID, assetTypeID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrBalanceNotFound
		}
		return nil, fmt.Errorf("failed to get balance: %w", err)
	}

	return balance, nil
}

// GetAllByAccount retrieves all balances for an account with asset type information.
func (r *balanceRepo) GetAllByAccount(ctx context.Context, accountID uuid.UUID) ([]domain.BalanceWithAsset, error) {
	query := `
		SELECT b.id, b.account_id, b.asset_type_id, b.available_balance, b.version, b.updated_at,
			   a.code as asset_code, a.name as asset_name
		FROM balances b
		JOIN asset_types a ON b.asset_type_id = a.id
		WHERE b.account_id = $1
		ORDER BY a.name
	`

	var balances []domain.BalanceWithAsset
	err := r.db.SelectContext(ctx, &balances, query, accountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get balances for account: %w", err)
	}

	return balances, nil
}

// Initialize creates a new balance record with zero balance.
func (r *balanceRepo) Initialize(ctx context.Context, tx *sqlx.Tx, accountID, assetTypeID uuid.UUID) (*domain.Balance, error) {
	balance := domain.NewBalance(accountID, assetTypeID)

	query := `
		INSERT INTO balances (id, account_id, asset_type_id, available_balance, version, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		ON CONFLICT (account_id, asset_type_id) DO NOTHING
		RETURNING id, updated_at
	`

	err := tx.QueryRowContext(ctx, query,
		balance.ID,
		balance.AccountID,
		balance.AssetTypeID,
		balance.AvailableBalance,
		balance.Version,
	).Scan(&balance.ID, &balance.UpdatedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// Balance already exists, fetch it
			return r.getByAccountAndAssetTx(ctx, tx, accountID, assetTypeID)
		}
		return nil, fmt.Errorf("failed to initialize balance: %w", err)
	}

	return balance, nil
}

// getByAccountAndAssetTx retrieves a balance within a transaction.
func (r *balanceRepo) getByAccountAndAssetTx(ctx context.Context, tx *sqlx.Tx, accountID, assetTypeID uuid.UUID) (*domain.Balance, error) {
	query := `
		SELECT id, account_id, asset_type_id, available_balance, version, updated_at
		FROM balances 
		WHERE account_id = $1 AND asset_type_id = $2
	`

	balance := &domain.Balance{}
	err := tx.GetContext(ctx, balance, query, accountID, assetTypeID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrBalanceNotFound
		}
		return nil, fmt.Errorf("failed to get balance: %w", err)
	}

	return balance, nil
}

// LockForUpdate acquires row-level locks on balances for the given accounts and asset type.
// Accounts are locked in sorted order to prevent deadlocks.
func (r *balanceRepo) LockForUpdate(ctx context.Context, tx *sqlx.Tx, accountIDs []uuid.UUID, assetTypeID uuid.UUID) (map[uuid.UUID]*domain.Balance, error) {
	if len(accountIDs) == 0 {
		return make(map[uuid.UUID]*domain.Balance), nil
	}

	// Sort account IDs to ensure consistent lock ordering (prevents deadlocks)
	sortedIDs := make([]uuid.UUID, len(accountIDs))
	copy(sortedIDs, accountIDs)
	sort.Slice(sortedIDs, func(i, j int) bool {
		return sortedIDs[i].String() < sortedIDs[j].String()
	})

	query := `
		SELECT id, account_id, asset_type_id, available_balance, version, updated_at
		FROM balances
		WHERE account_id = ANY($1) AND asset_type_id = $2
		ORDER BY account_id
		FOR UPDATE
	`

	var balances []domain.Balance
	err := tx.SelectContext(ctx, &balances, query, pq.Array(sortedIDs), assetTypeID)
	if err != nil {
		return nil, fmt.Errorf("failed to lock balances: %w", err)
	}

	// Build result map
	result := make(map[uuid.UUID]*domain.Balance, len(balances))
	for i := range balances {
		result[balances[i].AccountID] = &balances[i]
	}

	return result, nil
}

// Update updates a balance within a transaction.
func (r *balanceRepo) Update(ctx context.Context, tx *sqlx.Tx, balance *domain.Balance) error {
	query := `
		UPDATE balances
		SET available_balance = $1, version = $2, updated_at = NOW()
		WHERE id = $3 AND version = $4
	`

	result, err := tx.ExecContext(ctx, query,
		balance.AvailableBalance,
		balance.Version,
		balance.ID,
		balance.Version-1, // Check against the previous version
	)
	if err != nil {
		return fmt.Errorf("failed to update balance: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check rows affected: %w", err)
	}
	if rows == 0 {
		return domain.ErrConcurrencyConflict
	}

	return nil
}

// Credit adds the specified amount to the balance.
func (r *balanceRepo) Credit(ctx context.Context, tx *sqlx.Tx, accountID, assetTypeID uuid.UUID, amount decimal.Decimal) (*domain.Balance, error) {
	query := `
		UPDATE balances
		SET available_balance = available_balance + $1,
			version = version + 1,
			updated_at = NOW()
		WHERE account_id = $2 AND asset_type_id = $3
		RETURNING id, account_id, asset_type_id, available_balance, version, updated_at
	`

	balance := &domain.Balance{}
	err := tx.GetContext(ctx, balance, query, amount, accountID, assetTypeID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrBalanceNotFound
		}
		return nil, fmt.Errorf("failed to credit balance: %w", err)
	}

	return balance, nil
}

// Debit subtracts the specified amount from the balance.
// The CHECK constraint in the database ensures balance cannot go negative.
func (r *balanceRepo) Debit(ctx context.Context, tx *sqlx.Tx, accountID, assetTypeID uuid.UUID, amount decimal.Decimal) (*domain.Balance, error) {
	query := `
		UPDATE balances
		SET available_balance = available_balance - $1,
			version = version + 1,
			updated_at = NOW()
		WHERE account_id = $2 AND asset_type_id = $3
		RETURNING id, account_id, asset_type_id, available_balance, version, updated_at
	`

	balance := &domain.Balance{}
	err := tx.GetContext(ctx, balance, query, amount, accountID, assetTypeID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrBalanceNotFound
		}
		// Check for CHECK constraint violation (insufficient funds)
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23514" { // check_violation
				return nil, domain.ErrInsufficientFunds
			}
		}
		return nil, fmt.Errorf("failed to debit balance: %w", err)
	}

	return balance, nil
}
