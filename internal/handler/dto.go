package handler

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/dinoventures/wallet-service/internal/domain"
)

// ============================
// Request DTOs
// ============================

// CreateAccountRequest represents the request to create a new account.
type CreateAccountRequest struct {
	ExternalID string `json:"external_id" binding:"required,min=1,max=255"`
	Name       string `json:"name" binding:"required,min=1,max=255"`
}

// TransactionRequest is the base request for all transaction types.
type TransactionRequest struct {
	AccountID string `json:"account_id" binding:"required,uuid"`
	AssetType string `json:"asset_type" binding:"required,min=1,max=50"`
	Amount    string `json:"amount" binding:"required"`
	Reference string `json:"reference" binding:"max=255"`
}

// TopUpRequest represents a top-up transaction request.
type TopUpRequest = TransactionRequest

// BonusRequest represents a bonus transaction request.
type BonusRequest = TransactionRequest

// SpendRequest represents a spend transaction request.
type SpendRequest = TransactionRequest

// ============================
// Response DTOs
// ============================

// AccountResponse represents an account in API responses.
type AccountResponse struct {
	ID          uuid.UUID `json:"id"`
	ExternalID  string    `json:"external_id"`
	Name        string    `json:"name"`
	AccountType string    `json:"account_type"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// BalanceResponse represents a balance in API responses.
type BalanceResponse struct {
	AssetType        string          `json:"asset_type"`
	AssetName        string          `json:"asset_name"`
	AvailableBalance decimal.Decimal `json:"available_balance"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

// BalancesResponse represents multiple balances in API responses.
type BalancesResponse struct {
	AccountID uuid.UUID         `json:"account_id"`
	Balances  []BalanceResponse `json:"balances"`
}

// TransactionResponse represents a transaction in API responses.
type TransactionResponse struct {
	ID                   uuid.UUID       `json:"id"`
	IdempotencyKey       string          `json:"idempotency_key"`
	TransactionType      string          `json:"transaction_type"`
	Status               string          `json:"status"`
	SourceAccountID      uuid.UUID       `json:"source_account_id"`
	DestinationAccountID uuid.UUID       `json:"destination_account_id"`
	AssetType            string          `json:"asset_type,omitempty"`
	Amount               decimal.Decimal `json:"amount"`
	Reference            string          `json:"reference,omitempty"`
	NewBalance           decimal.Decimal `json:"new_balance,omitempty"`
	CreatedAt            time.Time       `json:"created_at"`
	CompletedAt          *time.Time      `json:"completed_at,omitempty"`
}

// TransactionListResponse represents a list of transactions.
type TransactionListResponse struct {
	Transactions []TransactionResponse `json:"transactions"`
	Limit        int                   `json:"limit"`
	Offset       int                   `json:"offset"`
}

// AssetTypeResponse represents an asset type in API responses.
type AssetTypeResponse struct {
	ID          uuid.UUID `json:"id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
}

// AssetTypesResponse represents a list of asset types.
type AssetTypesResponse struct {
	AssetTypes []AssetTypeResponse `json:"asset_types"`
}

// ============================
// Mappers
// ============================

// ToAccountResponse maps a domain account to an API response.
func ToAccountResponse(account *domain.Account) AccountResponse {
	return AccountResponse{
		ID:          account.ID,
		ExternalID:  account.ExternalID,
		Name:        account.Name,
		AccountType: string(account.AccountType),
		CreatedAt:   account.CreatedAt,
		UpdatedAt:   account.UpdatedAt,
	}
}

// ToBalanceResponse maps a domain balance with asset to an API response.
func ToBalanceResponse(balance *domain.BalanceWithAsset) BalanceResponse {
	return BalanceResponse{
		AssetType:        balance.AssetCode,
		AssetName:        balance.AssetName,
		AvailableBalance: balance.AvailableBalance,
		UpdatedAt:        balance.UpdatedAt,
	}
}

// ToBalancesResponse maps multiple balances to an API response.
func ToBalancesResponse(accountID uuid.UUID, balances []domain.BalanceWithAsset) BalancesResponse {
	resp := BalancesResponse{
		AccountID: accountID,
		Balances:  make([]BalanceResponse, len(balances)),
	}
	for i := range balances {
		resp.Balances[i] = ToBalanceResponse(&balances[i])
	}
	return resp
}

// ToTransactionResponse maps a domain transaction to an API response.
func ToTransactionResponse(tx *domain.Transaction, newBalance decimal.Decimal) TransactionResponse {
	return TransactionResponse{
		ID:                   tx.ID,
		IdempotencyKey:       tx.IdempotencyKey,
		TransactionType:      string(tx.TransactionType),
		Status:               string(tx.Status),
		SourceAccountID:      tx.SourceAccountID,
		DestinationAccountID: tx.DestinationAccountID,
		Amount:               tx.Amount,
		Reference:            tx.Reference,
		NewBalance:           newBalance,
		CreatedAt:            tx.CreatedAt,
		CompletedAt:          tx.CompletedAt,
	}
}
