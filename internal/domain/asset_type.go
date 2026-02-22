// Package domain contains the core business entities and rules for the wallet service.
package domain

import (
	"time"

	"github.com/google/uuid"
)

// AssetType represents a type of asset/credit that can be tracked in the wallet.
// Examples: Gold Coins, Diamonds, Loyalty Points.
type AssetType struct {
	ID          uuid.UUID `db:"id" json:"id"`
	Code        string    `db:"code" json:"code"`
	Name        string    `db:"name" json:"name"`
	Description string    `db:"description" json:"description,omitempty"`
	IsActive    bool      `db:"is_active" json:"is_active"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
}

// Predefined asset type codes for the wallet system.
const (
	AssetTypeGoldCoins     = "GOLD_COINS"
	AssetTypeDiamonds      = "DIAMONDS"
	AssetTypeLoyaltyPoints = "LOYALTY_POINTS"
)

// Validate checks if the asset type has valid data.
func (a *AssetType) Validate() error {
	if a.Code == "" {
		return &ValidationError{Field: "code", Message: "code is required"}
	}
	if a.Name == "" {
		return &ValidationError{Field: "name", Message: "name is required"}
	}
	return nil
}
