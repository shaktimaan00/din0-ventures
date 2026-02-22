package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Balance represents the current balance of a specific asset type for an account.
// The Version field is used for optimistic locking to detect concurrent modifications.
type Balance struct {
	ID               uuid.UUID       `db:"id" json:"id"`
	AccountID        uuid.UUID       `db:"account_id" json:"account_id"`
	AssetTypeID      uuid.UUID       `db:"asset_type_id" json:"asset_type_id"`
	AvailableBalance decimal.Decimal `db:"available_balance" json:"available_balance"`
	Version          int64           `db:"version" json:"-"`
	UpdatedAt        time.Time       `db:"updated_at" json:"updated_at"`
}

// CanDebit checks if the balance has sufficient funds for the given amount.
func (b *Balance) CanDebit(amount decimal.Decimal) bool {
	return b.AvailableBalance.GreaterThanOrEqual(amount)
}

// Credit adds the given amount to the balance.
// Returns the new balance after the credit.
func (b *Balance) Credit(amount decimal.Decimal) decimal.Decimal {
	b.AvailableBalance = b.AvailableBalance.Add(amount)
	b.Version++
	b.UpdatedAt = time.Now()
	return b.AvailableBalance
}

// Debit subtracts the given amount from the balance.
// Returns an error if insufficient funds, otherwise returns the new balance.
func (b *Balance) Debit(amount decimal.Decimal) (decimal.Decimal, error) {
	if !b.CanDebit(amount) {
		return decimal.Zero, ErrInsufficientFunds
	}
	b.AvailableBalance = b.AvailableBalance.Sub(amount)
	b.Version++
	b.UpdatedAt = time.Now()
	return b.AvailableBalance, nil
}

// NewBalance creates a new balance record with zero initial balance.
func NewBalance(accountID, assetTypeID uuid.UUID) *Balance {
	return &Balance{
		ID:               uuid.New(),
		AccountID:        accountID,
		AssetTypeID:      assetTypeID,
		AvailableBalance: decimal.Zero,
		Version:          1,
		UpdatedAt:        time.Now(),
	}
}

// BalanceWithAsset represents a balance with its associated asset type information.
// Used for API responses that need to include asset type details.
type BalanceWithAsset struct {
	Balance
	AssetCode string `db:"asset_code" json:"asset_code"`
	AssetName string `db:"asset_name" json:"asset_name"`
}
