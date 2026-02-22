package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

	"github.com/dinoventures/wallet-service/internal/domain"
)

// accountRepo implements AccountRepository using PostgreSQL.
type accountRepo struct {
	db *sqlx.DB
}

// NewAccountRepository creates a new account repository.
func NewAccountRepository(db *sqlx.DB) AccountRepository {
	return &accountRepo{db: db}
}

// Create creates a new account. Returns ErrDuplicateExternalID if external_id exists.
func (r *accountRepo) Create(ctx context.Context, account *domain.Account) error {
	if account.ID == uuid.Nil {
		account.ID = uuid.New()
	}

	query := `
		INSERT INTO accounts (id, external_id, account_type, name, created_at)
		VALUES ($1, $2, $3, $4, NOW())
		RETURNING created_at
	`

	err := r.db.QueryRowContext(ctx, query,
		account.ID,
		account.ExternalID,
		account.AccountType,
		account.Name,
	).Scan(&account.CreatedAt)

	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" { // unique_violation
				return domain.ErrDuplicateExternalID
			}
		}
		return fmt.Errorf("failed to create account: %w", err)
	}

	return nil
}

// GetByID retrieves an account by its ID.
func (r *accountRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Account, error) {
	query := `SELECT id, external_id, account_type, name, created_at FROM accounts WHERE id = $1`

	account := &domain.Account{}
	err := r.db.GetContext(ctx, account, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrAccountNotFound
		}
		return nil, fmt.Errorf("failed to get account by ID: %w", err)
	}

	return account, nil
}

// GetByExternalID retrieves an account by its external ID.
func (r *accountRepo) GetByExternalID(ctx context.Context, externalID string) (*domain.Account, error) {
	query := `SELECT id, external_id, account_type, name, created_at FROM accounts WHERE external_id = $1`

	account := &domain.Account{}
	err := r.db.GetContext(ctx, account, query, externalID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrAccountNotFound
		}
		return nil, fmt.Errorf("failed to get account by external ID: %w", err)
	}

	return account, nil
}

// List retrieves accounts with pagination.
func (r *accountRepo) List(ctx context.Context, limit, offset int) ([]domain.Account, error) {
	pagination := ValidatePagination(limit, offset)

	query := `
		SELECT id, external_id, account_type, name, created_at 
		FROM accounts 
		ORDER BY created_at DESC 
		LIMIT $1 OFFSET $2
	`

	var accounts []domain.Account
	err := r.db.SelectContext(ctx, &accounts, query, pagination.Limit, pagination.Offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list accounts: %w", err)
	}

	return accounts, nil
}

// GetSystemAccount retrieves a system account by its external ID.
func (r *accountRepo) GetSystemAccount(ctx context.Context, externalID string) (*domain.Account, error) {
	query := `
		SELECT id, external_id, account_type, name, created_at 
		FROM accounts 
		WHERE external_id = $1 AND account_type = 'SYSTEM'
	`

	account := &domain.Account{}
	err := r.db.GetContext(ctx, account, query, externalID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrAccountNotFound
		}
		return nil, fmt.Errorf("failed to get system account: %w", err)
	}

	return account, nil
}
