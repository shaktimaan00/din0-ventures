// Package service implements the business logic for the wallet service.
//
// The main components are:
//   - TransactionService: Handles top-up, bonus, and spend operations
//   - AccountService: Manages account creation and queries
//
// Concurrency is handled through pessimistic locking at the database level.
// All operations support idempotency through unique transaction keys.
package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"

	"github.com/dinoventures/wallet-service/internal/database"
	"github.com/dinoventures/wallet-service/internal/domain"
	"github.com/dinoventures/wallet-service/internal/repository"
)

// TransactionService handles all transaction-related business logic.
type TransactionService struct {
	db            *database.DB
	accountRepo   repository.AccountRepository
	balanceRepo   repository.BalanceRepository
	txRepo        repository.TransactionRepository
	ledgerRepo    repository.LedgerRepository
	assetTypeRepo repository.AssetTypeRepository
}

// NewTransactionService creates a new transaction service.
func NewTransactionService(
	db *database.DB,
	accountRepo repository.AccountRepository,
	balanceRepo repository.BalanceRepository,
	txRepo repository.TransactionRepository,
	ledgerRepo repository.LedgerRepository,
	assetTypeRepo repository.AssetTypeRepository,
) *TransactionService {
	return &TransactionService{
		db:            db,
		accountRepo:   accountRepo,
		balanceRepo:   balanceRepo,
		txRepo:        txRepo,
		ledgerRepo:    ledgerRepo,
		assetTypeRepo: assetTypeRepo,
	}
}

// TransactionInput contains common input parameters for all transaction types.
type TransactionInput struct {
	AccountID      uuid.UUID
	AssetTypeCode  string
	Amount         decimal.Decimal
	IdempotencyKey string
	Reference      string
}

// TransactionResult contains the result of a transaction operation.
type TransactionResult struct {
	Transaction *domain.Transaction
	NewBalance  decimal.Decimal
}

// Validate validates the transaction input.
func (i *TransactionInput) Validate() error {
	if i.AccountID == uuid.Nil {
		return domain.NewValidationError("account_id", "account_id is required")
	}
	if i.AssetTypeCode == "" {
		return domain.NewValidationError("asset_type", "asset_type is required")
	}
	if i.Amount.LessThanOrEqual(decimal.Zero) {
		return domain.ErrInvalidAmount
	}
	if i.IdempotencyKey == "" {
		return domain.NewValidationError("idempotency_key", "idempotency_key is required")
	}
	return nil
}

// TopUp processes a credit top-up, transferring from Treasury to User account.
// Flow: Treasury (DEBIT) -> User (CREDIT)
func (s *TransactionService) TopUp(ctx context.Context, input TransactionInput) (*TransactionResult, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}

	// Check for existing transaction with same idempotency key
	existing, err := s.txRepo.GetByIdempotencyKey(ctx, input.IdempotencyKey)
	if err == nil {
		// Transaction already exists, return it (idempotent)
		balance, _ := s.balanceRepo.GetByAccountAndAsset(ctx, input.AccountID, existing.AssetTypeID)
		return &TransactionResult{
			Transaction: existing,
			NewBalance:  balance.AvailableBalance,
		}, nil
	}

	// Get asset type
	assetType, err := s.assetTypeRepo.GetByCode(ctx, input.AssetTypeCode)
	if err != nil {
		return nil, fmt.Errorf("failed to get asset type: %w", err)
	}

	// Get Treasury account (source)
	treasury, err := s.accountRepo.GetSystemAccount(ctx, domain.SystemAccountTreasury)
	if err != nil {
		return nil, fmt.Errorf("failed to get treasury account: %w", err)
	}

	// Get User account (destination)
	userAccount, err := s.accountRepo.GetByID(ctx, input.AccountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user account: %w", err)
	}

	return s.processTransaction(ctx,
		domain.TransactionTypeTopUp,
		treasury.ID,
		userAccount.ID,
		assetType.ID,
		input.Amount,
		input.IdempotencyKey,
		input.Reference,
	)
}

// Bonus processes a bonus credit, transferring from Revenue to User account.
// Flow: Revenue (DEBIT) -> User (CREDIT)
func (s *TransactionService) Bonus(ctx context.Context, input TransactionInput) (*TransactionResult, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}

	// Check for existing transaction with same idempotency key
	existing, err := s.txRepo.GetByIdempotencyKey(ctx, input.IdempotencyKey)
	if err == nil {
		balance, _ := s.balanceRepo.GetByAccountAndAsset(ctx, input.AccountID, existing.AssetTypeID)
		return &TransactionResult{
			Transaction: existing,
			NewBalance:  balance.AvailableBalance,
		}, nil
	}

	// Get asset type
	assetType, err := s.assetTypeRepo.GetByCode(ctx, input.AssetTypeCode)
	if err != nil {
		return nil, fmt.Errorf("failed to get asset type: %w", err)
	}

	// Get Revenue account (source)
	revenue, err := s.accountRepo.GetSystemAccount(ctx, domain.SystemAccountRevenue)
	if err != nil {
		return nil, fmt.Errorf("failed to get revenue account: %w", err)
	}

	// Get User account (destination)
	userAccount, err := s.accountRepo.GetByID(ctx, input.AccountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user account: %w", err)
	}

	return s.processTransaction(ctx,
		domain.TransactionTypeBonus,
		revenue.ID,
		userAccount.ID,
		assetType.ID,
		input.Amount,
		input.IdempotencyKey,
		input.Reference,
	)
}

// Spend processes a spend operation, transferring from User to Revenue account.
// Flow: User (DEBIT) -> Revenue (CREDIT)
func (s *TransactionService) Spend(ctx context.Context, input TransactionInput) (*TransactionResult, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}

	// Check for existing transaction with same idempotency key
	existing, err := s.txRepo.GetByIdempotencyKey(ctx, input.IdempotencyKey)
	if err == nil {
		balance, _ := s.balanceRepo.GetByAccountAndAsset(ctx, input.AccountID, existing.AssetTypeID)
		return &TransactionResult{
			Transaction: existing,
			NewBalance:  balance.AvailableBalance,
		}, nil
	}

	// Get asset type
	assetType, err := s.assetTypeRepo.GetByCode(ctx, input.AssetTypeCode)
	if err != nil {
		return nil, fmt.Errorf("failed to get asset type: %w", err)
	}

	// Get User account (source)
	userAccount, err := s.accountRepo.GetByID(ctx, input.AccountID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user account: %w", err)
	}

	// Get Revenue account (destination)
	revenue, err := s.accountRepo.GetSystemAccount(ctx, domain.SystemAccountRevenue)
	if err != nil {
		return nil, fmt.Errorf("failed to get revenue account: %w", err)
	}

	return s.processTransaction(ctx,
		domain.TransactionTypeSpend,
		userAccount.ID,
		revenue.ID,
		assetType.ID,
		input.Amount,
		input.IdempotencyKey,
		input.Reference,
	)
}

// processTransaction is the core transaction processing logic.
// It handles idempotency, locking, ledger entries, and balance updates atomically.
func (s *TransactionService) processTransaction(
	ctx context.Context,
	txType domain.TransactionType,
	sourceAccountID, destAccountID uuid.UUID,
	assetTypeID uuid.UUID,
	amount decimal.Decimal,
	idempotencyKey string,
	reference string,
) (*TransactionResult, error) {
	var result *TransactionResult

	err := s.db.WithTransaction(ctx, func(tx *sqlx.Tx) error {
		// Set lock timeout to prevent long waits
		if err := database.SetLockTimeout(ctx, tx, s.db.GetLockTimeout()); err != nil {
			return err
		}

		// Lock balances in consistent order (sorted by account ID) to prevent deadlocks
		accountIDs := []uuid.UUID{sourceAccountID, destAccountID}
		balances, err := s.balanceRepo.LockForUpdate(ctx, tx, accountIDs, assetTypeID)
		if err != nil {
			return fmt.Errorf("failed to lock balances: %w", err)
		}

		sourceBalance, ok := balances[sourceAccountID]
		if !ok {
			return domain.ErrBalanceNotFound
		}
		if _, ok := balances[destAccountID]; !ok {
			return domain.ErrBalanceNotFound
		}

		// For spend transactions, validate sufficient balance
		if txType == domain.TransactionTypeSpend {
			if !sourceBalance.CanDebit(amount) {
				return domain.ErrInsufficientFunds
			}
		}

		// Create transaction record
		transaction := domain.NewTransaction(
			idempotencyKey,
			txType,
			sourceAccountID,
			destAccountID,
			assetTypeID,
			amount,
			reference,
		)

		if err := s.txRepo.Create(ctx, tx, transaction); err != nil {
			return err
		}

		// Update balances
		newSourceBalance, err := s.balanceRepo.Debit(ctx, tx, sourceAccountID, assetTypeID, amount)
		if err != nil {
			return fmt.Errorf("failed to debit source: %w", err)
		}

		newDestBalance, err := s.balanceRepo.Credit(ctx, tx, destAccountID, assetTypeID, amount)
		if err != nil {
			return fmt.Errorf("failed to credit destination: %w", err)
		}

		// Create double-entry ledger
		debitEntry, creditEntry := domain.CreateDoubleEntry(
			transaction.ID,
			sourceAccountID,
			destAccountID,
			assetTypeID,
			amount,
			newSourceBalance.AvailableBalance,
			newDestBalance.AvailableBalance,
		)

		if err := s.ledgerRepo.CreateEntries(ctx, tx, []*domain.LedgerEntry{debitEntry, creditEntry}); err != nil {
			return fmt.Errorf("failed to create ledger entries: %w", err)
		}

		// Mark transaction as completed
		if err := s.txRepo.UpdateStatus(ctx, tx, transaction.ID, domain.TransactionStatusCompleted); err != nil {
			return fmt.Errorf("failed to update transaction status: %w", err)
		}
		transaction.MarkCompleted()

		// Determine which balance to return (user's balance)
		var userBalance decimal.Decimal
		if txType == domain.TransactionTypeSpend {
			userBalance = newSourceBalance.AvailableBalance
		} else {
			userBalance = newDestBalance.AvailableBalance
		}

		result = &TransactionResult{
			Transaction: transaction,
			NewBalance:  userBalance,
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return result, nil
}

// GetTransaction retrieves a transaction by ID.
func (s *TransactionService) GetTransaction(ctx context.Context, id uuid.UUID) (*domain.Transaction, error) {
	return s.txRepo.GetByID(ctx, id)
}

// GetTransactionByIdempotencyKey retrieves a transaction by its idempotency key.
func (s *TransactionService) GetTransactionByIdempotencyKey(ctx context.Context, key string) (*domain.Transaction, error) {
	return s.txRepo.GetByIdempotencyKey(ctx, key)
}

// ListTransactionsByAccount retrieves transactions for an account.
func (s *TransactionService) ListTransactionsByAccount(ctx context.Context, accountID uuid.UUID, limit, offset int) ([]domain.Transaction, error) {
	return s.txRepo.ListByAccount(ctx, accountID, limit, offset)
}
