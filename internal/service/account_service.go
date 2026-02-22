package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/dinoventures/wallet-service/internal/database"
	"github.com/dinoventures/wallet-service/internal/domain"
	"github.com/dinoventures/wallet-service/internal/repository"
)

// AccountService handles account-related business logic.
type AccountService struct {
	db            *database.DB
	accountRepo   repository.AccountRepository
	balanceRepo   repository.BalanceRepository
	assetTypeRepo repository.AssetTypeRepository
}

// NewAccountService creates a new account service.
func NewAccountService(
	db *database.DB,
	accountRepo repository.AccountRepository,
	balanceRepo repository.BalanceRepository,
	assetTypeRepo repository.AssetTypeRepository,
) *AccountService {
	return &AccountService{
		db:            db,
		accountRepo:   accountRepo,
		balanceRepo:   balanceRepo,
		assetTypeRepo: assetTypeRepo,
	}
}

// CreateAccountInput contains the input for creating an account.
type CreateAccountInput struct {
	ExternalID string
	Name       string
}

// Validate validates the create account input.
func (i *CreateAccountInput) Validate() error {
	if i.ExternalID == "" {
		return domain.NewValidationError("external_id", "external_id is required")
	}
	if i.Name == "" {
		return domain.NewValidationError("name", "name is required")
	}
	return nil
}

// CreateAccount creates a new user account with initial zero balances for all asset types.
func (s *AccountService) CreateAccount(ctx context.Context, input CreateAccountInput) (*domain.Account, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}

	// Check if account already exists (idempotent)
	existing, err := s.accountRepo.GetByExternalID(ctx, input.ExternalID)
	if err == nil {
		return existing, nil
	}

	account := domain.NewUserAccount(input.ExternalID, input.Name)

	// Create account and initialize balances in a transaction
	err = s.db.WithTransaction(ctx, func(tx *sqlx.Tx) error {
		// Create account
		if err := s.accountRepo.Create(ctx, account); err != nil {
			return fmt.Errorf("failed to create account: %w", err)
		}

		// Get all active asset types
		assetTypes, err := s.assetTypeRepo.List(ctx)
		if err != nil {
			return fmt.Errorf("failed to get asset types: %w", err)
		}

		// Initialize zero balance for each asset type
		for _, at := range assetTypes {
			_, err := s.balanceRepo.Initialize(ctx, tx, account.ID, at.ID)
			if err != nil {
				return fmt.Errorf("failed to initialize balance for asset %s: %w", at.Code, err)
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return account, nil
}

// GetAccount retrieves an account by ID.
func (s *AccountService) GetAccount(ctx context.Context, id uuid.UUID) (*domain.Account, error) {
	return s.accountRepo.GetByID(ctx, id)
}

// GetAccountByExternalID retrieves an account by external ID.
func (s *AccountService) GetAccountByExternalID(ctx context.Context, externalID string) (*domain.Account, error) {
	return s.accountRepo.GetByExternalID(ctx, externalID)
}

// ListAccounts retrieves accounts with pagination.
func (s *AccountService) ListAccounts(ctx context.Context, limit, offset int) ([]domain.Account, error) {
	return s.accountRepo.List(ctx, limit, offset)
}

// GetBalances retrieves all balances for an account.
func (s *AccountService) GetBalances(ctx context.Context, accountID uuid.UUID) ([]domain.BalanceWithAsset, error) {
	// Verify account exists
	_, err := s.accountRepo.GetByID(ctx, accountID)
	if err != nil {
		return nil, err
	}

	return s.balanceRepo.GetAllByAccount(ctx, accountID)
}

// GetBalance retrieves a specific balance for an account and asset type.
func (s *AccountService) GetBalance(ctx context.Context, accountID uuid.UUID, assetTypeCode string) (*domain.Balance, error) {
	// Get asset type
	assetType, err := s.assetTypeRepo.GetByCode(ctx, assetTypeCode)
	if err != nil {
		return nil, err
	}

	return s.balanceRepo.GetByAccountAndAsset(ctx, accountID, assetType.ID)
}

// GetAssetTypes retrieves all active asset types.
func (s *AccountService) GetAssetTypes(ctx context.Context) ([]domain.AssetType, error) {
	return s.assetTypeRepo.List(ctx)
}
