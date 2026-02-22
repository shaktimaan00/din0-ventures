package service_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dinoventures/wallet-service/internal/database"
	"github.com/dinoventures/wallet-service/internal/domain"
	"github.com/dinoventures/wallet-service/internal/repository"
	"github.com/dinoventures/wallet-service/internal/service"
	"github.com/dinoventures/wallet-service/internal/testutil"
)

var (
	testDB      *testutil.TestDatabase
	testDBConn  *database.DB
	txService   *service.TransactionService
	acctService *service.AccountService
	fixtures    *testutil.TestFixtures
)

func TestMain(m *testing.M) {
	ctx := context.Background()

	var err error
	testDB, err = testutil.NewTestDatabase(ctx)
	if err != nil {
		panic("failed to create test database: " + err.Error())
	}

	// Create database.DB wrapper
	testDBConn = database.NewFromDB(testDB.DB)

	code := m.Run()

	testDB.Close(ctx)
	if code != 0 {
		panic("tests failed")
	}
}

func setupServices(t *testing.T) {
	t.Helper()
	ctx := context.Background()

	require.NoError(t, testDB.TruncateTables(ctx))
	fixtures = testutil.SetupFixtures(t, testDB.DB)

	// Create repositories
	accountRepo := repository.NewAccountRepository(testDB.DB)
	balanceRepo := repository.NewBalanceRepository(testDB.DB)
	txRepo := repository.NewTransactionRepository(testDB.DB)
	ledgerRepo := repository.NewLedgerRepository(testDB.DB)
	assetTypeRepo := repository.NewAssetTypeRepository(testDB.DB)

	// Create services
	txService = service.NewTransactionService(testDBConn, accountRepo, balanceRepo, txRepo, ledgerRepo, assetTypeRepo)
	acctService = service.NewAccountService(testDBConn, accountRepo, balanceRepo, assetTypeRepo)
}

func TestTransactionService_TopUp(t *testing.T) {
	setupServices(t)
	ctx := context.Background()

	// Create test account
	account := testutil.CreateTestAccount(t, testDB.DB, fixtures, testutil.RandomExternalID(), "Test User")

	tests := []struct {
		name       string
		input      service.TransactionInput
		wantErr    error
		wantAmount decimal.Decimal
	}{
		{
			name: "successful top-up",
			input: service.TransactionInput{
				AccountID:      account.ID,
				AssetTypeCode:  "GOLD_COINS",
				Amount:         decimal.NewFromInt(100),
				IdempotencyKey: testutil.RandomIdempotencyKey(),
			},
			wantErr:    nil,
			wantAmount: decimal.NewFromInt(100),
		},
		{
			name: "invalid amount - zero",
			input: service.TransactionInput{
				AccountID:      account.ID,
				AssetTypeCode:  "GOLD_COINS",
				Amount:         decimal.Zero,
				IdempotencyKey: testutil.RandomIdempotencyKey(),
			},
			wantErr: domain.ErrInvalidAmount,
		},
		{
			name: "invalid amount - negative",
			input: service.TransactionInput{
				AccountID:      account.ID,
				AssetTypeCode:  "GOLD_COINS",
				Amount:         decimal.NewFromInt(-50),
				IdempotencyKey: testutil.RandomIdempotencyKey(),
			},
			wantErr: domain.ErrInvalidAmount,
		},
		{
			name: "missing idempotency key",
			input: service.TransactionInput{
				AccountID:     account.ID,
				AssetTypeCode: "GOLD_COINS",
				Amount:        decimal.NewFromInt(100),
			},
			wantErr: nil, // ValidationError
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := txService.TopUp(ctx, tt.input)
			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				return
			}
			if tt.name == "missing idempotency key" {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, domain.TransactionStatusCompleted, result.Transaction.Status)
			assert.True(t, result.NewBalance.GreaterThanOrEqual(tt.wantAmount))
		})
	}
}

func TestTransactionService_TopUp_Idempotency(t *testing.T) {
	setupServices(t)
	ctx := context.Background()

	account := testutil.CreateTestAccount(t, testDB.DB, fixtures, testutil.RandomExternalID(), "Test User")
	idempotencyKey := testutil.RandomIdempotencyKey()

	input := service.TransactionInput{
		AccountID:      account.ID,
		AssetTypeCode:  "GOLD_COINS",
		Amount:         decimal.NewFromInt(100),
		IdempotencyKey: idempotencyKey,
	}

	// First call
	result1, err := txService.TopUp(ctx, input)
	require.NoError(t, err)
	assert.True(t, result1.NewBalance.Equal(decimal.NewFromInt(100)))

	// Second call with same idempotency key - should return same result
	result2, err := txService.TopUp(ctx, input)
	require.NoError(t, err)
	assert.Equal(t, result1.Transaction.ID, result2.Transaction.ID)
	// Balance should still be 100 (not 200)
	balance := testutil.GetBalance(t, testDB.DB, account.ID, fixtures.GoldCoins.ID)
	assert.True(t, balance.Equal(decimal.NewFromInt(100)))
}

func TestTransactionService_Bonus(t *testing.T) {
	setupServices(t)
	ctx := context.Background()

	account := testutil.CreateTestAccount(t, testDB.DB, fixtures, testutil.RandomExternalID(), "Test User")

	result, err := txService.Bonus(ctx, service.TransactionInput{
		AccountID:      account.ID,
		AssetTypeCode:  "DIAMONDS",
		Amount:         decimal.NewFromInt(50),
		IdempotencyKey: testutil.RandomIdempotencyKey(),
	})
	require.NoError(t, err)
	assert.Equal(t, domain.TransactionTypeBonus, result.Transaction.TransactionType)
	assert.True(t, result.NewBalance.Equal(decimal.NewFromInt(50)))
}

func TestTransactionService_Spend(t *testing.T) {
	setupServices(t)
	ctx := context.Background()

	account := testutil.CreateTestAccount(t, testDB.DB, fixtures, testutil.RandomExternalID(), "Test User")

	// First top-up to have some balance
	_, err := txService.TopUp(ctx, service.TransactionInput{
		AccountID:      account.ID,
		AssetTypeCode:  "GOLD_COINS",
		Amount:         decimal.NewFromInt(100),
		IdempotencyKey: testutil.RandomIdempotencyKey(),
	})
	require.NoError(t, err)

	t.Run("successful spend", func(t *testing.T) {
		result, err := txService.Spend(ctx, service.TransactionInput{
			AccountID:      account.ID,
			AssetTypeCode:  "GOLD_COINS",
			Amount:         decimal.NewFromInt(30),
			IdempotencyKey: testutil.RandomIdempotencyKey(),
		})
		require.NoError(t, err)
		assert.Equal(t, domain.TransactionTypeSpend, result.Transaction.TransactionType)
		assert.True(t, result.NewBalance.Equal(decimal.NewFromInt(70)))
	})

	t.Run("insufficient funds", func(t *testing.T) {
		_, err := txService.Spend(ctx, service.TransactionInput{
			AccountID:      account.ID,
			AssetTypeCode:  "GOLD_COINS",
			Amount:         decimal.NewFromInt(1000), // More than available
			IdempotencyKey: testutil.RandomIdempotencyKey(),
		})
		assert.ErrorIs(t, err, domain.ErrInsufficientFunds)
	})
}

func TestTransactionService_DoubleEntry(t *testing.T) {
	setupServices(t)
	ctx := context.Background()

	account := testutil.CreateTestAccount(t, testDB.DB, fixtures, testutil.RandomExternalID(), "Test User")

	// Record initial Treasury balance
	initialTreasuryBalance := testutil.GetBalance(t, testDB.DB, fixtures.Treasury.ID, fixtures.GoldCoins.ID)

	// Top-up 100 gold coins
	_, err := txService.TopUp(ctx, service.TransactionInput{
		AccountID:      account.ID,
		AssetTypeCode:  "GOLD_COINS",
		Amount:         decimal.NewFromInt(100),
		IdempotencyKey: testutil.RandomIdempotencyKey(),
	})
	require.NoError(t, err)

	// Verify user balance increased
	userBalance := testutil.GetBalance(t, testDB.DB, account.ID, fixtures.GoldCoins.ID)
	assert.True(t, userBalance.Equal(decimal.NewFromInt(100)))

	// Verify Treasury balance decreased
	finalTreasuryBalance := testutil.GetBalance(t, testDB.DB, fixtures.Treasury.ID, fixtures.GoldCoins.ID)
	expectedTreasury := initialTreasuryBalance.Sub(decimal.NewFromInt(100))
	assert.True(t, finalTreasuryBalance.Equal(expectedTreasury))
}

func TestTransactionService_InvalidAssetType(t *testing.T) {
	setupServices(t)
	ctx := context.Background()

	account := testutil.CreateTestAccount(t, testDB.DB, fixtures, testutil.RandomExternalID(), "Test User")

	_, err := txService.TopUp(ctx, service.TransactionInput{
		AccountID:      account.ID,
		AssetTypeCode:  "INVALID_ASSET",
		Amount:         decimal.NewFromInt(100),
		IdempotencyKey: testutil.RandomIdempotencyKey(),
	})
	assert.ErrorIs(t, err, domain.ErrAssetTypeNotFound)
}

func TestTransactionService_InvalidAccountID(t *testing.T) {
	setupServices(t)
	ctx := context.Background()

	_, err := txService.TopUp(ctx, service.TransactionInput{
		AccountID:      uuid.New(), // Non-existent account
		AssetTypeCode:  "GOLD_COINS",
		Amount:         decimal.NewFromInt(100),
		IdempotencyKey: testutil.RandomIdempotencyKey(),
	})
	assert.ErrorIs(t, err, domain.ErrAccountNotFound)
}
