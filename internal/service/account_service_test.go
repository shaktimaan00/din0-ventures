package service_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dinoventures/wallet-service/internal/domain"
	"github.com/dinoventures/wallet-service/internal/service"
	"github.com/dinoventures/wallet-service/internal/testutil"
)

func TestAccountService_CreateAccount(t *testing.T) {
	setupServices(t)
	ctx := context.Background()

	t.Run("successful creation", func(t *testing.T) {
		input := service.CreateAccountInput{
			ExternalID: testutil.RandomExternalID(),
			Name:       "Test User",
		}

		account, err := acctService.CreateAccount(ctx, input)
		require.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, account.ID)
		assert.Equal(t, input.ExternalID, account.ExternalID)
		assert.Equal(t, domain.AccountTypeUser, account.AccountType)

		// Verify balances were initialized
		balances, err := acctService.GetBalances(ctx, account.ID)
		require.NoError(t, err)
		assert.Len(t, balances, 3) // All 3 asset types
	})

	t.Run("idempotent creation", func(t *testing.T) {
		externalID := testutil.RandomExternalID()
		input := service.CreateAccountInput{
			ExternalID: externalID,
			Name:       "Test User",
		}

		account1, err := acctService.CreateAccount(ctx, input)
		require.NoError(t, err)

		// Create again with same external ID
		account2, err := acctService.CreateAccount(ctx, input)
		require.NoError(t, err)
		assert.Equal(t, account1.ID, account2.ID)
	})

	t.Run("validation error - missing external ID", func(t *testing.T) {
		input := service.CreateAccountInput{
			Name: "Test User",
		}
		_, err := acctService.CreateAccount(ctx, input)
		assert.Error(t, err)
	})

	t.Run("validation error - missing name", func(t *testing.T) {
		input := service.CreateAccountInput{
			ExternalID: testutil.RandomExternalID(),
		}
		_, err := acctService.CreateAccount(ctx, input)
		assert.Error(t, err)
	})
}

func TestAccountService_GetAccount(t *testing.T) {
	setupServices(t)
	ctx := context.Background()

	account := testutil.CreateTestAccount(t, testDB.DB, fixtures, testutil.RandomExternalID(), "Test User")

	t.Run("found", func(t *testing.T) {
		found, err := acctService.GetAccount(ctx, account.ID)
		require.NoError(t, err)
		assert.Equal(t, account.ID, found.ID)
		assert.Equal(t, account.Name, found.Name)
	})

	t.Run("not found", func(t *testing.T) {
		_, err := acctService.GetAccount(ctx, uuid.New())
		assert.ErrorIs(t, err, domain.ErrAccountNotFound)
	})
}

func TestAccountService_GetBalances(t *testing.T) {
	setupServices(t)
	ctx := context.Background()

	account := testutil.CreateTestAccount(t, testDB.DB, fixtures, testutil.RandomExternalID(), "Test User")
	testutil.SetAccountBalance(t, testDB.DB, account.ID, fixtures.GoldCoins.ID, decimal.NewFromInt(100))
	testutil.SetAccountBalance(t, testDB.DB, account.ID, fixtures.Diamonds.ID, decimal.NewFromInt(50))

	balances, err := acctService.GetBalances(ctx, account.ID)
	require.NoError(t, err)
	assert.Len(t, balances, 3)

	// Verify specific balances
	balanceMap := make(map[string]decimal.Decimal)
	for _, b := range balances {
		balanceMap[b.AssetCode] = b.AvailableBalance
	}
	assert.True(t, balanceMap["GOLD_COINS"].Equal(decimal.NewFromInt(100)))
	assert.True(t, balanceMap["DIAMONDS"].Equal(decimal.NewFromInt(50)))
	assert.True(t, balanceMap["LOYALTY_POINTS"].Equal(decimal.Zero))
}

func TestAccountService_GetBalance(t *testing.T) {
	setupServices(t)
	ctx := context.Background()

	account := testutil.CreateTestAccount(t, testDB.DB, fixtures, testutil.RandomExternalID(), "Test User")
	testutil.SetAccountBalance(t, testDB.DB, account.ID, fixtures.GoldCoins.ID, decimal.NewFromInt(100))

	t.Run("found", func(t *testing.T) {
		balance, err := acctService.GetBalance(ctx, account.ID, "GOLD_COINS")
		require.NoError(t, err)
		assert.True(t, balance.AvailableBalance.Equal(decimal.NewFromInt(100)))
	})

	t.Run("invalid asset type", func(t *testing.T) {
		_, err := acctService.GetBalance(ctx, account.ID, "INVALID")
		assert.ErrorIs(t, err, domain.ErrAssetTypeNotFound)
	})
}

func TestAccountService_GetAssetTypes(t *testing.T) {
	setupServices(t)
	ctx := context.Background()

	assetTypes, err := acctService.GetAssetTypes(ctx)
	require.NoError(t, err)
	assert.Len(t, assetTypes, 3)

	codes := make(map[string]bool)
	for _, at := range assetTypes {
		codes[at.Code] = true
	}
	assert.True(t, codes["GOLD_COINS"])
	assert.True(t, codes["DIAMONDS"])
	assert.True(t, codes["LOYALTY_POINTS"])
}
