package repository_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dinoventures/wallet-service/internal/domain"
	"github.com/dinoventures/wallet-service/internal/repository"
	"github.com/dinoventures/wallet-service/internal/testutil"
)

func TestAssetTypeRepo_GetByID(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, testDB.TruncateTables(ctx))
	fixtures := testutil.SetupFixtures(t, testDB.DB)

	repo := repository.NewAssetTypeRepository(testDB.DB)

	t.Run("found", func(t *testing.T) {
		assetType, err := repo.GetByID(ctx, fixtures.GoldCoins.ID)
		require.NoError(t, err)
		assert.Equal(t, "GOLD_COINS", assetType.Code)
		assert.Equal(t, "Gold Coins", assetType.Name)
	})

	t.Run("not found", func(t *testing.T) {
		_, err := repo.GetByID(ctx, uuid.New())
		assert.ErrorIs(t, err, domain.ErrAssetTypeNotFound)
	})
}

func TestAssetTypeRepo_GetByCode(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, testDB.TruncateTables(ctx))
	fixtures := testutil.SetupFixtures(t, testDB.DB)

	repo := repository.NewAssetTypeRepository(testDB.DB)

	t.Run("found", func(t *testing.T) {
		assetType, err := repo.GetByCode(ctx, "DIAMONDS")
		require.NoError(t, err)
		assert.Equal(t, fixtures.Diamonds.ID, assetType.ID)
		assert.Equal(t, "Diamonds", assetType.Name)
	})

	t.Run("not found", func(t *testing.T) {
		_, err := repo.GetByCode(ctx, "NONEXISTENT")
		assert.ErrorIs(t, err, domain.ErrAssetTypeNotFound)
	})
}

func TestAssetTypeRepo_List(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, testDB.TruncateTables(ctx))
	fixtures := testutil.SetupFixtures(t, testDB.DB)
	_ = fixtures

	repo := repository.NewAssetTypeRepository(testDB.DB)

	assetTypes, err := repo.List(ctx)
	require.NoError(t, err)
	assert.Len(t, assetTypes, 3)

	// Verify all expected codes are present
	codes := make(map[string]bool)
	for _, at := range assetTypes {
		codes[at.Code] = true
	}
	assert.True(t, codes["GOLD_COINS"])
	assert.True(t, codes["DIAMONDS"])
	assert.True(t, codes["LOYALTY_POINTS"])
}
