package domain

import (
	"time"

	"github.com/google/uuid"
)

// AccountType represents the type of account in the system.
type AccountType string

// Account types supported by the wallet system.
const (
	AccountTypeUser   AccountType = "USER"
	AccountTypeSystem AccountType = "SYSTEM"
)

// Predefined system account external IDs.
const (
	SystemAccountTreasury = "SYSTEM_TREASURY"
	SystemAccountRevenue  = "SYSTEM_REVENUE"
)

// Account represents a user or system account that can hold asset balances.
type Account struct {
	ID          uuid.UUID   `db:"id" json:"id"`
	ExternalID  string      `db:"external_id" json:"external_id"`
	AccountType AccountType `db:"account_type" json:"account_type"`
	Name        string      `db:"name" json:"name"`
	CreatedAt   time.Time   `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time   `db:"updated_at" json:"updated_at"`
}

// IsSystem returns true if this is a system account (Treasury or Revenue).
func (a *Account) IsSystem() bool {
	return a.AccountType == AccountTypeSystem
}

// IsUser returns true if this is a user account.
func (a *Account) IsUser() bool {
	return a.AccountType == AccountTypeUser
}

// Validate checks if the account has valid data.
func (a *Account) Validate() error {
	if a.ExternalID == "" {
		return &ValidationError{Field: "external_id", Message: "external_id is required"}
	}
	if a.Name == "" {
		return &ValidationError{Field: "name", Message: "name is required"}
	}
	if a.AccountType != AccountTypeUser && a.AccountType != AccountTypeSystem {
		return &ValidationError{Field: "account_type", Message: "account_type must be USER or SYSTEM"}
	}
	return nil
}

// NewUserAccount creates a new user account with the given external ID and name.
func NewUserAccount(externalID, name string) *Account {
	return &Account{
		ID:          uuid.New(),
		ExternalID:  externalID,
		AccountType: AccountTypeUser,
		Name:        name,
		CreatedAt:   time.Now(),
	}
}
