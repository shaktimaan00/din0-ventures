package repository_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dinoventures/wallet-service/internal/domain"
	"github.com/dinoventures/wallet-service/internal/repository"
	"github.com/dinoventures/wallet-service/internal/testutil"
)

func TestBalanceRepo_GetByAccountAndAsset(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, testDB.TruncateTables(ctx))
	fixtures := testutil.SetupFixtures(t, testDB.DB)

	repo := repository.NewBalanceRepository(testDB.DB)
	account := testutil.CreateTestAccount(t, testDB.DB, fixtures, testutil.RandomExternalID(), "Test User")

	t.Run("found", func(t *testing.T) {
		balance, err := repo.GetByAccountAndAsset(ctx, account.ID, fixtures.GoldCoins.ID)
		require.NoError(t, err)
		assert.Equal(t, account.ID, balance.AccountID)
		assert.Equal(t, fixtures.GoldCoins.ID, balance.AssetTypeID)
		assert.True(t, balance.AvailableBalance.Equal(decimal.Zero))
	})

	t.Run("not found", func(t *testing.T) {
		_, err := repo.GetByAccountAndAsset(ctx, uuid.New(), fixtures.GoldCoins.ID)
		assert.ErrorIs(t, err, domain.ErrBalanceNotFound)
	})
}

func TestBalanceRepo_GetAllByAccount(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, testDB.TruncateTables(ctx))
	fixtures := testutil.SetupFixtures(t, testDB.DB)

	repo := repository.NewBalanceRepository(testDB.DB)
	account := testutil.CreateTestAccount(t, testDB.DB, fixtures, testutil.RandomExternalID(), "Test User")

	// Set some balances
	testutil.SetAccountBalance(t, testDB.DB, account.ID, fixtures.GoldCoins.ID, decimal.NewFromInt(100))
	testutil.SetAccountBalance(t, testDB.DB, account.ID, fixtures.Diamonds.ID, decimal.NewFromInt(50))

	balances, err := repo.GetAllByAccount(ctx, account.ID)
	require.NoError(t, err)
	assert.Len(t, balances, 3) // All 3 asset types

	// Verify values
	balanceMap := make(map[string]decimal.Decimal)
	for _, b := range balances {
		balanceMap[b.AssetCode] = b.AvailableBalance
	}
	assert.True(t, balanceMap["GOLD_COINS"].Equal(decimal.NewFromInt(100)))
	assert.True(t, balanceMap["DIAMONDS"].Equal(decimal.NewFromInt(50)))
	assert.True(t, balanceMap["LOYALTY_POINTS"].Equal(decimal.Zero))
}

func TestBalanceRepo_Initialize(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, testDB.TruncateTables(ctx))
	fixtures := testutil.SetupFixtures(t, testDB.DB)

	repo := repository.NewBalanceRepository(testDB.DB)

	// Create account without balances
	account := &domain.Account{
		ID:          uuid.New(),
		ExternalID:  testutil.RandomExternalID(),
		AccountType: domain.AccountTypeUser,
		Name:        "New User",
	}
	accountRepo := repository.NewAccountRepository(testDB.DB)
	require.NoError(t, accountRepo.Create(ctx, account))

	tx, err := testDB.DB.Beginx()
	require.NoError(t, err)
	defer tx.Rollback()

	balance, err := repo.Initialize(ctx, tx, account.ID, fixtures.GoldCoins.ID)
	require.NoError(t, err)
	assert.Equal(t, account.ID, balance.AccountID)
	assert.True(t, balance.AvailableBalance.Equal(decimal.Zero))
	assert.Equal(t, int64(1), balance.Version)
}

func TestBalanceRepo_LockForUpdate(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, testDB.TruncateTables(ctx))
	fixtures := testutil.SetupFixtures(t, testDB.DB)

	repo := repository.NewBalanceRepository(testDB.DB)
	account1 := testutil.CreateTestAccount(t, testDB.DB, fixtures, testutil.RandomExternalID(), "User 1")
	account2 := testutil.CreateTestAccount(t, testDB.DB, fixtures, testutil.RandomExternalID(), "User 2")

	// Set balances
	testutil.SetAccountBalance(t, testDB.DB, account1.ID, fixtures.GoldCoins.ID, decimal.NewFromInt(100))
	testutil.SetAccountBalance(t, testDB.DB, account2.ID, fixtures.GoldCoins.ID, decimal.NewFromInt(200))

	tx, err := testDB.DB.Beginx()
	require.NoError(t, err)
	defer tx.Rollback()

	// Lock in any order - should return in consistent order
	balances, err := repo.LockForUpdate(ctx, tx, []uuid.UUID{account2.ID, account1.ID}, fixtures.GoldCoins.ID)
	require.NoError(t, err)
	assert.Len(t, balances, 2)

	assert.True(t, balances[account1.ID].AvailableBalance.Equal(decimal.NewFromInt(100)))
	assert.True(t, balances[account2.ID].AvailableBalance.Equal(decimal.NewFromInt(200)))
}

func TestBalanceRepo_CreditDebit(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, testDB.TruncateTables(ctx))
	fixtures := testutil.SetupFixtures(t, testDB.DB)

	repo := repository.NewBalanceRepository(testDB.DB)
	account := testutil.CreateTestAccount(t, testDB.DB, fixtures, testutil.RandomExternalID(), "Test User")

	t.Run("credit", func(t *testing.T) {
		tx, err := testDB.DB.Beginx()
		require.NoError(t, err)

		balance, err := repo.Credit(ctx, tx, account.ID, fixtures.GoldCoins.ID, decimal.NewFromInt(100))
		require.NoError(t, err)
		assert.True(t, balance.AvailableBalance.Equal(decimal.NewFromInt(100)))
		require.NoError(t, tx.Commit())
	})

	t.Run("debit", func(t *testing.T) {
		tx, err := testDB.DB.Beginx()
		require.NoError(t, err)

		balance, err := repo.Debit(ctx, tx, account.ID, fixtures.GoldCoins.ID, decimal.NewFromInt(30))
		require.NoError(t, err)
		assert.True(t, balance.AvailableBalance.Equal(decimal.NewFromInt(70)))
		require.NoError(t, tx.Commit())
	})

	t.Run("debit exceeds balance - check constraint violation", func(t *testing.T) {
		tx, err := testDB.DB.Beginx()
		require.NoError(t, err)
		defer tx.Rollback()

		// Try to debit more than available (70 remaining from previous test)
		_, err = repo.Debit(ctx, tx, account.ID, fixtures.GoldCoins.ID, decimal.NewFromInt(1000))
		require.Error(t, err, "should fail when debit exceeds balance")
	})
}
