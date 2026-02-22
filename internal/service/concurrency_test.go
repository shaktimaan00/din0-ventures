package service_test

import (
	"context"
	"sync"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dinoventures/wallet-service/internal/domain"
	"github.com/dinoventures/wallet-service/internal/service"
	"github.com/dinoventures/wallet-service/internal/testutil"
)

func TestConcurrentTopUps(t *testing.T) {
	setupServices(t)
	ctx := context.Background()

	account := testutil.CreateTestAccount(t, testDB.DB, fixtures, testutil.RandomExternalID(), "Concurrent User")

	numTopUps := 10
	topUpAmount := decimal.NewFromInt(100)
	expectedTotal := topUpAmount.Mul(decimal.NewFromInt(int64(numTopUps)))

	var wg sync.WaitGroup
	wg.Add(numTopUps)

	errors := make(chan error, numTopUps)

	for i := 0; i < numTopUps; i++ {
		go func() {
			defer wg.Done()
			_, err := txService.TopUp(ctx, service.TransactionInput{
				AccountID:      account.ID,
				AssetTypeCode:  "GOLD_COINS",
				Amount:         topUpAmount,
				IdempotencyKey: testutil.RandomIdempotencyKey(),
			})
			if err != nil {
				errors <- err
			}
		}()
	}

	wg.Wait()
	close(errors)

	// Check for any errors
	for err := range errors {
		t.Errorf("concurrent top-up error: %v", err)
	}

	// Verify final balance
	balance := testutil.GetBalance(t, testDB.DB, account.ID, fixtures.GoldCoins.ID)
	assert.True(t, balance.Equal(expectedTotal), "expected %s, got %s", expectedTotal, balance)
}

func TestConcurrentSpends(t *testing.T) {
	setupServices(t)
	ctx := context.Background()

	account := testutil.CreateTestAccount(t, testDB.DB, fixtures, testutil.RandomExternalID(), "Spender")
	initialBalance := decimal.NewFromInt(1000)
	testutil.SetAccountBalance(t, testDB.DB, account.ID, fixtures.GoldCoins.ID, initialBalance)

	numSpends := 10
	spendAmount := decimal.NewFromInt(50)

	var wg sync.WaitGroup
	wg.Add(numSpends)

	successCount := 0
	var mu sync.Mutex

	for i := 0; i < numSpends; i++ {
		go func() {
			defer wg.Done()
			_, err := txService.Spend(ctx, service.TransactionInput{
				AccountID:      account.ID,
				AssetTypeCode:  "GOLD_COINS",
				Amount:         spendAmount,
				IdempotencyKey: testutil.RandomIdempotencyKey(),
			})
			if err == nil {
				mu.Lock()
				successCount++
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	// All 10 spends of 50 should succeed (total 500 from 1000 balance)
	assert.Equal(t, 10, successCount)

	// Verify final balance
	balance := testutil.GetBalance(t, testDB.DB, account.ID, fixtures.GoldCoins.ID)
	expectedBalance := initialBalance.Sub(spendAmount.Mul(decimal.NewFromInt(int64(successCount))))
	assert.True(t, balance.Equal(expectedBalance))
}

func TestConcurrentSpendsExceedingBalance(t *testing.T) {
	setupServices(t)
	ctx := context.Background()

	account := testutil.CreateTestAccount(t, testDB.DB, fixtures, testutil.RandomExternalID(), "Limited Spender")
	initialBalance := decimal.NewFromInt(100)
	testutil.SetAccountBalance(t, testDB.DB, account.ID, fixtures.GoldCoins.ID, initialBalance)

	numSpends := 5
	spendAmount := decimal.NewFromInt(50) // Only 2 can succeed with 100 balance

	var wg sync.WaitGroup
	wg.Add(numSpends)

	successCount := 0
	insufficientCount := 0
	var mu sync.Mutex

	for i := 0; i < numSpends; i++ {
		go func() {
			defer wg.Done()
			_, err := txService.Spend(ctx, service.TransactionInput{
				AccountID:      account.ID,
				AssetTypeCode:  "GOLD_COINS",
				Amount:         spendAmount,
				IdempotencyKey: testutil.RandomIdempotencyKey(),
			})
			mu.Lock()
			if err == nil {
				successCount++
			} else if err == domain.ErrInsufficientFunds {
				insufficientCount++
			}
			mu.Unlock()
		}()
	}

	wg.Wait()

	// Only 2 should succeed (100 / 50 = 2)
	assert.Equal(t, 2, successCount, "expected exactly 2 successful spends")
	assert.Equal(t, 3, insufficientCount, "expected exactly 3 insufficient funds errors")

	// Verify final balance is 0
	balance := testutil.GetBalance(t, testDB.DB, account.ID, fixtures.GoldCoins.ID)
	assert.True(t, balance.Equal(decimal.Zero), "expected zero balance, got %s", balance)
}

func TestConcurrentMixedOperations(t *testing.T) {
	setupServices(t)
	ctx := context.Background()

	account := testutil.CreateTestAccount(t, testDB.DB, fixtures, testutil.RandomExternalID(), "Mixed User")
	testutil.SetAccountBalance(t, testDB.DB, account.ID, fixtures.GoldCoins.ID, decimal.NewFromInt(500))

	var wg sync.WaitGroup

	// 5 concurrent top-ups of 100 each
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = txService.TopUp(ctx, service.TransactionInput{
				AccountID:      account.ID,
				AssetTypeCode:  "GOLD_COINS",
				Amount:         decimal.NewFromInt(100),
				IdempotencyKey: testutil.RandomIdempotencyKey(),
			})
		}()
	}

	// 5 concurrent spends of 50 each
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = txService.Spend(ctx, service.TransactionInput{
				AccountID:      account.ID,
				AssetTypeCode:  "GOLD_COINS",
				Amount:         decimal.NewFromInt(50),
				IdempotencyKey: testutil.RandomIdempotencyKey(),
			})
		}()
	}

	wg.Wait()

	// Final balance: 500 + (5*100) - (5*50) = 500 + 500 - 250 = 750
	balance := testutil.GetBalance(t, testDB.DB, account.ID, fixtures.GoldCoins.ID)
	expectedBalance := decimal.NewFromInt(750)
	assert.True(t, balance.Equal(expectedBalance), "expected %s, got %s", expectedBalance, balance)
}

func TestIdempotencyUnderConcurrency(t *testing.T) {
	setupServices(t)
	ctx := context.Background()

	account := testutil.CreateTestAccount(t, testDB.DB, fixtures, testutil.RandomExternalID(), "Idempotent User")
	idempotencyKey := testutil.RandomIdempotencyKey()

	var wg sync.WaitGroup
	numConcurrent := 10

	wg.Add(numConcurrent)

	results := make(chan *service.TransactionResult, numConcurrent)
	errors := make(chan error, numConcurrent)

	for i := 0; i < numConcurrent; i++ {
		go func() {
			defer wg.Done()
			result, err := txService.TopUp(ctx, service.TransactionInput{
				AccountID:      account.ID,
				AssetTypeCode:  "GOLD_COINS",
				Amount:         decimal.NewFromInt(100),
				IdempotencyKey: idempotencyKey, // Same key for all!
			})
			if err != nil {
				errors <- err
			} else {
				results <- result
			}
		}()
	}

	wg.Wait()
	close(results)
	close(errors)

	// Count successes and failures
	successCount := 0
	var txID string
	for result := range results {
		successCount++
		if txID == "" {
			txID = result.Transaction.ID.String()
		} else {
			// All should return the same transaction ID
			assert.Equal(t, txID, result.Transaction.ID.String())
		}
	}

	errorCount := 0
	for range errors {
		errorCount++
	}

	// Some should succeed and return same transaction
	require.Greater(t, successCount, 0)

	// Balance should be exactly 100 (not 100 * successCount)
	balance := testutil.GetBalance(t, testDB.DB, account.ID, fixtures.GoldCoins.ID)
	assert.True(t, balance.Equal(decimal.NewFromInt(100)), "expected 100, got %s", balance)
}
