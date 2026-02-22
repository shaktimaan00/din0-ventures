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

func TestLedgerRepo_CreateEntries(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, testDB.TruncateTables(ctx))
	fixtures := testutil.SetupFixtures(t, testDB.DB)

	ledgerRepo := repository.NewLedgerRepository(testDB.DB)
	txRepo := repository.NewTransactionRepository(testDB.DB)
	account := testutil.CreateTestAccount(t, testDB.DB, fixtures, testutil.RandomExternalID(), "Test User")

	tx, err := testDB.DB.Beginx()
	require.NoError(t, err)
	defer tx.Rollback()

	// Create a transaction first
	transaction := &domain.Transaction{
		ID:                   uuid.New(),
		IdempotencyKey:       testutil.RandomIdempotencyKey(),
		TransactionType:      domain.TransactionTypeTopUp,
		Status:               domain.TransactionStatusPending,
		SourceAccountID:      fixtures.Treasury.ID,
		DestinationAccountID: account.ID,
		AssetTypeID:          fixtures.GoldCoins.ID,
		Amount:               decimal.NewFromInt(100),
	}
	require.NoError(t, txRepo.Create(ctx, tx, transaction))

	// Create double-entry ledger entries
	debitEntry, creditEntry := domain.CreateDoubleEntry(
		transaction.ID,
		fixtures.Treasury.ID,
		account.ID,
		fixtures.GoldCoins.ID,
		decimal.NewFromInt(100),
		decimal.NewFromInt(999999900), // Treasury balance after
		decimal.NewFromInt(100),       // User balance after
	)

	err = ledgerRepo.CreateEntries(ctx, tx, []*domain.LedgerEntry{debitEntry, creditEntry})
	require.NoError(t, err)
	require.NoError(t, tx.Commit())

	// Verify entries were created
	createdEntries, err := ledgerRepo.GetByTransaction(ctx, transaction.ID)
	require.NoError(t, err)
	assert.Len(t, createdEntries, 2)
}

func TestLedgerRepo_GetByTransaction(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, testDB.TruncateTables(ctx))
	fixtures := testutil.SetupFixtures(t, testDB.DB)

	ledgerRepo := repository.NewLedgerRepository(testDB.DB)
	txRepo := repository.NewTransactionRepository(testDB.DB)
	account := testutil.CreateTestAccount(t, testDB.DB, fixtures, testutil.RandomExternalID(), "Test User")

	tx, err := testDB.DB.Beginx()
	require.NoError(t, err)

	transaction := &domain.Transaction{
		ID:                   uuid.New(),
		IdempotencyKey:       testutil.RandomIdempotencyKey(),
		TransactionType:      domain.TransactionTypeBonus,
		Status:               domain.TransactionStatusCompleted,
		SourceAccountID:      fixtures.Revenue.ID,
		DestinationAccountID: account.ID,
		AssetTypeID:          fixtures.Diamonds.ID,
		Amount:               decimal.NewFromInt(50),
	}
	require.NoError(t, txRepo.Create(ctx, tx, transaction))

	debitEntry, creditEntry := domain.CreateDoubleEntry(
		transaction.ID,
		fixtures.Revenue.ID,
		account.ID,
		fixtures.Diamonds.ID,
		decimal.NewFromInt(50),
		decimal.NewFromInt(999999950),
		decimal.NewFromInt(50),
	)
	require.NoError(t, ledgerRepo.CreateEntries(ctx, tx, []*domain.LedgerEntry{debitEntry, creditEntry}))
	require.NoError(t, tx.Commit())

	// Test GetByTransaction
	result, err := ledgerRepo.GetByTransaction(ctx, transaction.ID)
	require.NoError(t, err)
	assert.Len(t, result, 2)

	// Verify one DEBIT and one CREDIT
	var hasDebit, hasCredit bool
	for _, entry := range result {
		if entry.EntryType == domain.EntryTypeDebit {
			hasDebit = true
			assert.Equal(t, fixtures.Revenue.ID, entry.AccountID)
		}
		if entry.EntryType == domain.EntryTypeCredit {
			hasCredit = true
			assert.Equal(t, account.ID, entry.AccountID)
		}
	}
	assert.True(t, hasDebit, "should have a DEBIT entry")
	assert.True(t, hasCredit, "should have a CREDIT entry")
}

func TestLedgerRepo_GetByAccount(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, testDB.TruncateTables(ctx))
	fixtures := testutil.SetupFixtures(t, testDB.DB)

	ledgerRepo := repository.NewLedgerRepository(testDB.DB)
	txRepo := repository.NewTransactionRepository(testDB.DB)
	account := testutil.CreateTestAccount(t, testDB.DB, fixtures, testutil.RandomExternalID(), "Test User")

	// Create multiple transactions with ledger entries
	for i := 0; i < 3; i++ {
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
			Amount:               decimal.NewFromInt(int64((i + 1) * 10)),
		}
		require.NoError(t, txRepo.Create(ctx, tx, transaction))

		debitEntry, creditEntry := domain.CreateDoubleEntry(
			transaction.ID, fixtures.Treasury.ID, account.ID, fixtures.GoldCoins.ID,
			decimal.NewFromInt(int64((i+1)*10)), decimal.Zero, decimal.Zero,
		)
		require.NoError(t, ledgerRepo.CreateEntries(ctx, tx, []*domain.LedgerEntry{debitEntry, creditEntry}))
		require.NoError(t, tx.Commit())
	}

	// Get entries for user account
	entries, err := ledgerRepo.GetByAccount(ctx, account.ID, 10, 0)
	require.NoError(t, err)
	assert.Len(t, entries, 3) // 3 CREDIT entries for the user
}
