package testutil

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"

	"github.com/dinoventures/wallet-service/internal/domain"
)

// TestFixtures contains pre-created test data.
type TestFixtures struct {
	GoldCoins     *domain.AssetType
	Diamonds      *domain.AssetType
	LoyaltyPoints *domain.AssetType
	Treasury      *domain.Account
	Revenue       *domain.Account
}

// SetupFixtures creates standard test data in the database.
func SetupFixtures(t *testing.T, db *sqlx.DB) *TestFixtures {
	t.Helper()
	ctx := context.Background()

	fixtures := &TestFixtures{}

	// Create asset types
	fixtures.GoldCoins = createAssetType(t, db, "GOLD_COINS", "Gold Coins", "In-game currency")
	fixtures.Diamonds = createAssetType(t, db, "DIAMONDS", "Diamonds", "Premium currency")
	fixtures.LoyaltyPoints = createAssetType(t, db, "LOYALTY_POINTS", "Loyalty Points", "Reward points")

	// Create system accounts
	fixtures.Treasury = createSystemAccount(t, db, domain.SystemAccountTreasury, "Treasury")
	fixtures.Revenue = createSystemAccount(t, db, domain.SystemAccountRevenue, "Revenue")

	// Create balances for system accounts (with large initial balances)
	largeBalance := decimal.NewFromInt(1000000000)
	assetTypes := []*domain.AssetType{fixtures.GoldCoins, fixtures.Diamonds, fixtures.LoyaltyPoints}

	for _, at := range assetTypes {
		createBalance(t, db, fixtures.Treasury.ID, at.ID, largeBalance)
		createBalance(t, db, fixtures.Revenue.ID, at.ID, largeBalance)
	}

	// Verify setup
	var count int
	err := db.GetContext(ctx, &count, "SELECT COUNT(*) FROM asset_types")
	require.NoError(t, err)
	require.Equal(t, 3, count, "expected 3 asset types")

	return fixtures
}

// CreateTestAccount creates a user account with zero balances for all asset types.
func CreateTestAccount(t *testing.T, db *sqlx.DB, fixtures *TestFixtures, externalID, name string) *domain.Account {
	t.Helper()
	ctx := context.Background()

	account := &domain.Account{
		ID:          uuid.New(),
		ExternalID:  externalID,
		AccountType: domain.AccountTypeUser,
		Name:        name,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}

	_, err := db.ExecContext(ctx, `
		INSERT INTO accounts (id, external_id, account_type, name, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, account.ID, account.ExternalID, account.AccountType, account.Name, account.CreatedAt, account.UpdatedAt)
	require.NoError(t, err)

	// Create zero balances for all asset types
	for _, at := range []*domain.AssetType{fixtures.GoldCoins, fixtures.Diamonds, fixtures.LoyaltyPoints} {
		createBalance(t, db, account.ID, at.ID, decimal.Zero)
	}

	return account
}

func createAssetType(t *testing.T, db *sqlx.DB, code, name, description string) *domain.AssetType {
	t.Helper()
	ctx := context.Background()

	at := &domain.AssetType{
		ID:          uuid.New(),
		Code:        code,
		Name:        name,
		Description: description,
		CreatedAt:   time.Now().UTC(),
	}

	_, err := db.ExecContext(ctx, `
		INSERT INTO asset_types (id, code, name, description, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`, at.ID, at.Code, at.Name, at.Description, at.CreatedAt)
	require.NoError(t, err)

	return at
}

func createSystemAccount(t *testing.T, db *sqlx.DB, externalID, name string) *domain.Account {
	t.Helper()
	ctx := context.Background()

	account := &domain.Account{
		ID:          uuid.New(),
		ExternalID:  externalID,
		AccountType: domain.AccountTypeSystem,
		Name:        name,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}

	_, err := db.ExecContext(ctx, `
		INSERT INTO accounts (id, external_id, account_type, name, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, account.ID, account.ExternalID, account.AccountType, account.Name, account.CreatedAt, account.UpdatedAt)
	require.NoError(t, err)

	return account
}

func createBalance(t *testing.T, db *sqlx.DB, accountID, assetTypeID uuid.UUID, amount decimal.Decimal) {
	t.Helper()
	ctx := context.Background()

	_, err := db.ExecContext(ctx, `
		INSERT INTO balances (id, account_id, asset_type_id, available_balance, version, updated_at)
		VALUES ($1, $2, $3, $4, 1, NOW())
	`, uuid.New(), accountID, assetTypeID, amount)
	require.NoError(t, err)
}

// RandomExternalID generates a unique external ID for tests.
func RandomExternalID() string {
	return "test_" + uuid.New().String()[:8]
}

// RandomIdempotencyKey generates a unique idempotency key for tests.
func RandomIdempotencyKey() string {
	return "idem_" + uuid.New().String()
}

// SetAccountBalance updates an account's balance for testing.
func SetAccountBalance(t *testing.T, db *sqlx.DB, accountID, assetTypeID uuid.UUID, amount decimal.Decimal) {
	t.Helper()
	ctx := context.Background()

	_, err := db.ExecContext(ctx, `
		UPDATE balances SET available_balance = $1, version = version + 1, updated_at = NOW()
		WHERE account_id = $2 AND asset_type_id = $3
	`, amount, accountID, assetTypeID)
	require.NoError(t, err)
}

// GetBalance retrieves an account's balance for verification.
func GetBalance(t *testing.T, db *sqlx.DB, accountID, assetTypeID uuid.UUID) decimal.Decimal {
	t.Helper()
	ctx := context.Background()

	var balance decimal.Decimal
	err := db.GetContext(ctx, &balance, `
		SELECT available_balance FROM balances
		WHERE account_id = $1 AND asset_type_id = $2
	`, accountID, assetTypeID)
	require.NoError(t, err)

	return balance
}
