package handler_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dinoventures/wallet-service/internal/handler"
	"github.com/dinoventures/wallet-service/internal/testutil"
)

func TestTopUp(t *testing.T) {
	setupTestServer(t)

	account := testutil.CreateTestAccount(t, getDB(), getFixtures(), testutil.RandomExternalID(), "Test User")

	t.Run("success", func(t *testing.T) {
		body := handler.TopUpRequest{
			AccountID: account.ID.String(),
			AssetType: "GOLD_COINS",
			Amount:    "100.00",
		}
		headers := map[string]string{
			"Idempotency-Key": testutil.RandomIdempotencyKey(),
		}

		w := doRequest("POST", "/api/v1/transactions/topup", body, headers)

		assert.Equal(t, http.StatusCreated, w.Code)

		var resp handler.TransactionResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "TOP_UP", resp.TransactionType)
		assert.Equal(t, "COMPLETED", resp.Status)
	})

	t.Run("missing idempotency key", func(t *testing.T) {
		body := handler.TopUpRequest{
			AccountID: account.ID.String(),
			AssetType: "GOLD_COINS",
			Amount:    "100.00",
		}

		w := doRequest("POST", "/api/v1/transactions/topup", body, nil)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("validation error - invalid amount", func(t *testing.T) {
		body := handler.TopUpRequest{
			AccountID: account.ID.String(),
			AssetType: "GOLD_COINS",
			Amount:    "invalid",
		}
		headers := map[string]string{
			"Idempotency-Key": testutil.RandomIdempotencyKey(),
		}

		w := doRequest("POST", "/api/v1/transactions/topup", body, headers)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("validation error - missing account_id", func(t *testing.T) {
		body := handler.TopUpRequest{
			AssetType: "GOLD_COINS",
			Amount:    "100.00",
		}
		headers := map[string]string{
			"Idempotency-Key": testutil.RandomIdempotencyKey(),
		}

		w := doRequest("POST", "/api/v1/transactions/topup", body, headers)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestBonus(t *testing.T) {
	setupTestServer(t)

	account := testutil.CreateTestAccount(t, getDB(), getFixtures(), testutil.RandomExternalID(), "Test User")

	body := handler.BonusRequest{
		AccountID: account.ID.String(),
		AssetType: "DIAMONDS",
		Amount:    "50.00",
	}
	headers := map[string]string{
		"Idempotency-Key": testutil.RandomIdempotencyKey(),
	}

	w := doRequest("POST", "/api/v1/transactions/bonus", body, headers)

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp handler.TransactionResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "BONUS", resp.TransactionType)
	assert.Equal(t, "COMPLETED", resp.Status)
}

func TestSpend(t *testing.T) {
	setupTestServer(t)

	account := testutil.CreateTestAccount(t, getDB(), getFixtures(), testutil.RandomExternalID(), "Test User")

	// First top up to have balance
	testutil.SetAccountBalance(t, getDB(), account.ID, getFixtures().GoldCoins.ID, decimal.NewFromInt(100))

	t.Run("success", func(t *testing.T) {
		body := handler.SpendRequest{
			AccountID: account.ID.String(),
			AssetType: "GOLD_COINS",
			Amount:    "30.00",
		}
		headers := map[string]string{
			"Idempotency-Key": testutil.RandomIdempotencyKey(),
		}

		w := doRequest("POST", "/api/v1/transactions/spend", body, headers)

		assert.Equal(t, http.StatusCreated, w.Code)

		var resp handler.TransactionResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "SPEND", resp.TransactionType)
	})

	t.Run("insufficient funds", func(t *testing.T) {
		body := handler.SpendRequest{
			AccountID: account.ID.String(),
			AssetType: "GOLD_COINS",
			Amount:    "10000.00", // More than available
		}
		headers := map[string]string{
			"Idempotency-Key": testutil.RandomIdempotencyKey(),
		}

		w := doRequest("POST", "/api/v1/transactions/spend", body, headers)

		assert.Equal(t, http.StatusPaymentRequired, w.Code)
	})
}

func TestGetTransaction(t *testing.T) {
	setupTestServer(t)

	account := testutil.CreateTestAccount(t, getDB(), getFixtures(), testutil.RandomExternalID(), "Test User")

	// Create a transaction first
	body := handler.TopUpRequest{
		AccountID: account.ID.String(),
		AssetType: "GOLD_COINS",
		Amount:    "100.00",
	}
	headers := map[string]string{
		"Idempotency-Key": testutil.RandomIdempotencyKey(),
	}

	w := doRequest("POST", "/api/v1/transactions/topup", body, headers)
	require.Equal(t, http.StatusCreated, w.Code)

	var created handler.TransactionResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &created))

	t.Run("found", func(t *testing.T) {
		w := doRequest("GET", fmt.Sprintf("/api/v1/transactions/%s", created.ID), nil, nil)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp handler.TransactionResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, created.ID, resp.ID)
		assert.Equal(t, "TOP_UP", resp.TransactionType)
	})

	t.Run("not found", func(t *testing.T) {
		w := doRequest("GET", fmt.Sprintf("/api/v1/transactions/%s", uuid.New()), nil, nil)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("invalid UUID", func(t *testing.T) {
		w := doRequest("GET", "/api/v1/transactions/invalid-uuid", nil, nil)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestListAccountTransactions(t *testing.T) {
	setupTestServer(t)

	account := testutil.CreateTestAccount(t, getDB(), getFixtures(), testutil.RandomExternalID(), "Test User")

	// Create some transactions
	for i := 0; i < 3; i++ {
		body := handler.TopUpRequest{
			AccountID: account.ID.String(),
			AssetType: "GOLD_COINS",
			Amount:    "10.00",
		}
		headers := map[string]string{
			"Idempotency-Key": testutil.RandomIdempotencyKey(),
		}
		w := doRequest("POST", "/api/v1/transactions/topup", body, headers)
		require.Equal(t, http.StatusCreated, w.Code)
	}

	t.Run("list all", func(t *testing.T) {
		w := doRequest("GET", fmt.Sprintf("/api/v1/accounts/%s/transactions", account.ID), nil, nil)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp handler.TransactionListResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Len(t, resp.Transactions, 3)
	})

	t.Run("pagination", func(t *testing.T) {
		w := doRequest("GET", fmt.Sprintf("/api/v1/accounts/%s/transactions?limit=2&offset=0", account.ID), nil, nil)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp handler.TransactionListResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Len(t, resp.Transactions, 2)
		assert.Equal(t, 2, resp.Limit)
		assert.Equal(t, 0, resp.Offset)
	})

	t.Run("non-existent account returns empty list", func(t *testing.T) {
		w := doRequest("GET", fmt.Sprintf("/api/v1/accounts/%s/transactions", uuid.New()), nil, nil)

		// Returns 200 with empty list for non-existent accounts (valid REST behavior)
		assert.Equal(t, http.StatusOK, w.Code)
		var resp handler.TransactionListResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Empty(t, resp.Transactions)
	})
}
