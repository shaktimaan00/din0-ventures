package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dinoventures/wallet-service/internal/domain"
	"github.com/dinoventures/wallet-service/internal/repository"
	"github.com/dinoventures/wallet-service/internal/testutil"
)

func TestTransactionRepo_Create(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, testDB.TruncateTables(ctx))
	fixtures := testutil.SetupFixtures(t, testDB.DB)

	repo := repository.NewTransactionRepository(testDB.DB)
	account := testutil.CreateTestAccount(t, testDB.DB, fixtures, testutil.RandomExternalID(), "Test User")

	t.Run("success", func(t *testing.T) {
		tx, err := testDB.DB.Beginx()
		require.NoError(t, err)
		defer tx.Rollback()

		transaction := &domain.Transaction{
			ID:                   uuid.New(),
			IdempotencyKey:       testutil.RandomIdempotencyKey(),
			TransactionType:      domain.TransactionTypeTopUp,
			Status:               domain.TransactionStatusPending,
			SourceAccountID:      fixtures.Treasury.ID,
			DestinationAccountID: account.ID,
			AssetTypeID:          fixtures.GoldCoins.ID,
			Amount:               decimal.NewFromInt(100),
			Reference:            "test-ref",
		}

		err = repo.Create(ctx, tx, transaction)
		require.NoError(t, err)
		assert.NotZero(t, transaction.CreatedAt)
		require.NoError(t, tx.Commit())
	})

	t.Run("duplicate idempotency key", func(t *testing.T) {
		idempotencyKey := testutil.RandomIdempotencyKey()

		// First transaction
		tx1, err := testDB.DB.Beginx()
		require.NoError(t, err)
		transaction1 := &domain.Transaction{
			ID:                   uuid.New(),
			IdempotencyKey:       idempotencyKey,
			TransactionType:      domain.TransactionTypeTopUp,
			Status:               domain.TransactionStatusPending,
			SourceAccountID:      fixtures.Treasury.ID,
			DestinationAccountID: account.ID,
			AssetTypeID:          fixtures.GoldCoins.ID,
			Amount:               decimal.NewFromInt(100),
		}
		require.NoError(t, repo.Create(ctx, tx1, transaction1))
		require.NoError(t, tx1.Commit())

		// Second transaction with same key
		tx2, err := testDB.DB.Beginx()
		require.NoError(t, err)
		defer tx2.Rollback()

		transaction2 := &domain.Transaction{
			ID:                   uuid.New(),
			IdempotencyKey:       idempotencyKey,
			TransactionType:      domain.TransactionTypeTopUp,
			Status:               domain.TransactionStatusPending,
			SourceAccountID:      fixtures.Treasury.ID,
			DestinationAccountID: account.ID,
			AssetTypeID:          fixtures.GoldCoins.ID,
			Amount:               decimal.NewFromInt(200),
		}
		err = repo.Create(ctx, tx2, transaction2)
		assert.ErrorIs(t, err, domain.ErrDuplicateIdempotencyKey)
	})
}

func TestTransactionRepo_GetByID(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, testDB.TruncateTables(ctx))
	fixtures := testutil.SetupFixtures(t, testDB.DB)

	repo := repository.NewTransactionRepository(testDB.DB)
	account := testutil.CreateTestAccount(t, testDB.DB, fixtures, testutil.RandomExternalID(), "Test User")

	// Create transaction
	tx, err := testDB.DB.Beginx()
	require.NoError(t, err)
	transaction := &domain.Transaction{
		ID:                   uuid.New(),
		IdempotencyKey:       testutil.RandomIdempotencyKey(),
		TransactionType:      domain.TransactionTypeTopUp,
		Status:               domain.TransactionStatusCompleted,
		SourceAccountID:      fixtures.Treasury.ID,
		DestinationAccountID: account.ID,
		AssetTypeID:          fixtures.GoldCoins.ID,
		Amount:               decimal.NewFromInt(100),
	}
	require.NoError(t, repo.Create(ctx, tx, transaction))
	require.NoError(t, tx.Commit())

	t.Run("found", func(t *testing.T) {
		found, err := repo.GetByID(ctx, transaction.ID)
		require.NoError(t, err)
		assert.Equal(t, transaction.ID, found.ID)
		assert.Equal(t, transaction.IdempotencyKey, found.IdempotencyKey)
		assert.True(t, transaction.Amount.Equal(found.Amount))
	})

	t.Run("not found", func(t *testing.T) {
		_, err := repo.GetByID(ctx, uuid.New())
		assert.ErrorIs(t, err, domain.ErrTransactionNotFound)
	})
}

func TestTransactionRepo_GetByIdempotencyKey(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, testDB.TruncateTables(ctx))
	fixtures := testutil.SetupFixtures(t, testDB.DB)

	repo := repository.NewTransactionRepository(testDB.DB)
	account := testutil.CreateTestAccount(t, testDB.DB, fixtures, testutil.RandomExternalID(), "Test User")

	idempotencyKey := testutil.RandomIdempotencyKey()

	tx, err := testDB.DB.Beginx()
	require.NoError(t, err)
	transaction := &domain.Transaction{
		ID:                   uuid.New(),
		IdempotencyKey:       idempotencyKey,
		TransactionType:      domain.TransactionTypeBonus,
		Status:               domain.TransactionStatusCompleted,
		SourceAccountID:      fixtures.Revenue.ID,
		DestinationAccountID: account.ID,
		AssetTypeID:          fixtures.Diamonds.ID,
		Amount:               decimal.NewFromInt(50),
	}
	require.NoError(t, repo.Create(ctx, tx, transaction))
	require.NoError(t, tx.Commit())

	t.Run("found", func(t *testing.T) {
		found, err := repo.GetByIdempotencyKey(ctx, idempotencyKey)
		require.NoError(t, err)
		assert.Equal(t, transaction.ID, found.ID)
	})

	t.Run("not found", func(t *testing.T) {
		_, err := repo.GetByIdempotencyKey(ctx, "nonexistent-key")
		assert.ErrorIs(t, err, domain.ErrTransactionNotFound)
	})
}

func TestTransactionRepo_UpdateStatus(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, testDB.TruncateTables(ctx))
	fixtures := testutil.SetupFixtures(t, testDB.DB)

	repo := repository.NewTransactionRepository(testDB.DB)
	account := testutil.CreateTestAccount(t, testDB.DB, fixtures, testutil.RandomExternalID(), "Test User")

	// Create pending transaction
	tx, err := testDB.DB.Beginx()
	require.NoError(t, err)
	transaction := &domain.Transaction{
		ID:                   uuid.New(),
		IdempotencyKey:       testutil.RandomIdempotencyKey(),
		TransactionType:      domain.TransactionTypeSpend,
		Status:               domain.TransactionStatusPending,
		SourceAccountID:      account.ID,
		DestinationAccountID: fixtures.Revenue.ID,
		AssetTypeID:          fixtures.GoldCoins.ID,
		Amount:               decimal.NewFromInt(25),
	}
	require.NoError(t, repo.Create(ctx, tx, transaction))

	// Update to completed
	err = repo.UpdateStatus(ctx, tx, transaction.ID, domain.TransactionStatusCompleted)
	require.NoError(t, err)
	require.NoError(t, tx.Commit())

	// Verify status changed
	found, err := repo.GetByID(ctx, transaction.ID)
	require.NoError(t, err)
	assert.Equal(t, domain.TransactionStatusCompleted, found.Status)
	assert.NotNil(t, found.CompletedAt)
}

func TestTransactionRepo_ListByAccount(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, testDB.TruncateTables(ctx))
	fixtures := testutil.SetupFixtures(t, testDB.DB)

	repo := repository.NewTransactionRepository(testDB.DB)
	account := testutil.CreateTestAccount(t, testDB.DB, fixtures, testutil.RandomExternalID(), "Test User")

	// Create multiple transactions
	for i := 1; i <= 5; i++ {
		tx, err := testDB.DB.Beginx()
		require.NoError(t, err)
		transaction := &domain.Transaction{
			ID:                   uuid.New(),
			IdempotencyKey:       testutil.RandomIdempotencyKey(),
			TransactionType:      domain.TransactionTypeTopUp,
			Status:               domain.TransactionStatusCompleted,
			SourceAccountID:      fixtures.Treasury.ID,
			DestinationAccountID: account.ID,
			AssetTypeID:          fixtures.GoldCoins.ID,
			Amount:               decimal.NewFromInt(int64(i * 10)),
		}
		require.NoError(t, repo.Create(ctx, tx, transaction))
		require.NoError(t, tx.Commit())
		time.Sleep(10 * time.Millisecond)
	}

	t.Run("list with pagination", func(t *testing.T) {
		transactions, err := repo.ListByAccount(ctx, account.ID, 3, 0)
		require.NoError(t, err)
		assert.Len(t, transactions, 3)
	})

	t.Run("list second page", func(t *testing.T) {
		transactions, err := repo.ListByAccount(ctx, account.ID, 3, 3)
		require.NoError(t, err)
		assert.Len(t, transactions, 2)
	})
}
