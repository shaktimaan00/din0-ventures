package handler_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dinoventures/wallet-service/internal/handler"
	"github.com/dinoventures/wallet-service/internal/testutil"
)

func TestHealthEndpoint(t *testing.T) {
	setupTestServer(t)

	w := doRequest("GET", "/health", nil, nil)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "healthy", resp["status"])
}

func TestReadyEndpoint(t *testing.T) {
	setupTestServer(t)

	w := doRequest("GET", "/ready", nil, nil)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "ready", resp["status"])
}

func TestCreateAccount(t *testing.T) {
	setupTestServer(t)

	t.Run("success", func(t *testing.T) {
		body := handler.CreateAccountRequest{
			ExternalID: testutil.RandomExternalID(),
			Name:       "Test User",
		}

		w := doRequest("POST", "/api/v1/accounts", body, nil)

		assert.Equal(t, http.StatusCreated, w.Code)

		var resp handler.AccountResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, body.ExternalID, resp.ExternalID)
		assert.Equal(t, body.Name, resp.Name)
		assert.NotEqual(t, uuid.Nil.String(), resp.ID)
	})

	t.Run("validation error - missing external_id", func(t *testing.T) {
		body := handler.CreateAccountRequest{
			Name: "Test User",
		}

		w := doRequest("POST", "/api/v1/accounts", body, nil)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("validation error - missing name", func(t *testing.T) {
		body := handler.CreateAccountRequest{
			ExternalID: testutil.RandomExternalID(),
		}

		w := doRequest("POST", "/api/v1/accounts", body, nil)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestGetAccount(t *testing.T) {
	setupTestServer(t)

	account := testutil.CreateTestAccount(t, getDB(), getFixtures(), testutil.RandomExternalID(), "Test User")

	t.Run("found", func(t *testing.T) {
		w := doRequest("GET", fmt.Sprintf("/api/v1/accounts/%s", account.ID), nil, nil)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp handler.AccountResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, account.ID, resp.ID)
		assert.Equal(t, account.ExternalID, resp.ExternalID)
	})

	t.Run("not found", func(t *testing.T) {
		w := doRequest("GET", fmt.Sprintf("/api/v1/accounts/%s", uuid.New()), nil, nil)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("invalid UUID", func(t *testing.T) {
		w := doRequest("GET", "/api/v1/accounts/invalid-uuid", nil, nil)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestGetAccountBalances(t *testing.T) {
	setupTestServer(t)

	account := testutil.CreateTestAccount(t, getDB(), getFixtures(), testutil.RandomExternalID(), "Test User")

	w := doRequest("GET", fmt.Sprintf("/api/v1/accounts/%s/balances", account.ID), nil, nil)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp handler.BalancesResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Len(t, resp.Balances, 3) // All 3 asset types
}

func TestGetAccountBalance(t *testing.T) {
	setupTestServer(t)

	account := testutil.CreateTestAccount(t, getDB(), getFixtures(), testutil.RandomExternalID(), "Test User")

	t.Run("found", func(t *testing.T) {
		w := doRequest("GET", fmt.Sprintf("/api/v1/accounts/%s/balances/GOLD_COINS", account.ID), nil, nil)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp handler.BalanceResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "GOLD_COINS", resp.AssetType)
	})

	t.Run("invalid asset type", func(t *testing.T) {
		w := doRequest("GET", fmt.Sprintf("/api/v1/accounts/%s/balances/INVALID", account.ID), nil, nil)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}

func TestListAssetTypes(t *testing.T) {
	setupTestServer(t)

	w := doRequest("GET", "/api/v1/asset-types", nil, nil)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp handler.AssetTypesResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Len(t, resp.AssetTypes, 3)
}
