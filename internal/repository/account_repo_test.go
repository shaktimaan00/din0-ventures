package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/dinoventures/wallet-service/internal/domain"
	"github.com/dinoventures/wallet-service/internal/repository"
	"github.com/dinoventures/wallet-service/internal/testutil"
)

var testDB *testutil.TestDatabase

func TestMain(m *testing.M) {
	ctx := context.Background()

	var err error
	testDB, err = testutil.NewTestDatabase(ctx)
	if err != nil {
		panic("failed to create test database: " + err.Error())
	}

	code := m.Run()

	testDB.Close(ctx)
	if code != 0 {
		panic("tests failed")
	}
}

func TestAccountRepo_Create(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, testDB.TruncateTables(ctx))
	fixtures := testutil.SetupFixtures(t, testDB.DB)
	_ = fixtures

	repo := repository.NewAccountRepository(testDB.DB)

	t.Run("success", func(t *testing.T) {
		account := &domain.Account{
			ID:          uuid.New(),
			ExternalID:  testutil.RandomExternalID(),
			AccountType: domain.AccountTypeUser,
			Name:        "Test User",
		}

		err := repo.Create(ctx, account)
		require.NoError(t, err)
		assert.NotZero(t, account.CreatedAt)
	})

	t.Run("duplicate external ID", func(t *testing.T) {
		externalID := testutil.RandomExternalID()

		account1 := &domain.Account{
			ID:          uuid.New(),
			ExternalID:  externalID,
			AccountType: domain.AccountTypeUser,
			Name:        "First User",
		}
		err := repo.Create(ctx, account1)
		require.NoError(t, err)

		account2 := &domain.Account{
			ID:          uuid.New(),
			ExternalID:  externalID,
			AccountType: domain.AccountTypeUser,
			Name:        "Second User",
		}
		err = repo.Create(ctx, account2)
		assert.ErrorIs(t, err, domain.ErrDuplicateExternalID)
	})

	t.Run("generates ID if not provided", func(t *testing.T) {
		account := &domain.Account{
			ExternalID:  testutil.RandomExternalID(),
			AccountType: domain.AccountTypeUser,
			Name:        "Auto ID User",
		}

		err := repo.Create(ctx, account)
		require.NoError(t, err)
		assert.NotEqual(t, uuid.Nil, account.ID)
	})
}

func TestAccountRepo_GetByID(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, testDB.TruncateTables(ctx))
	fixtures := testutil.SetupFixtures(t, testDB.DB)
	_ = fixtures

	repo := repository.NewAccountRepository(testDB.DB)

	t.Run("found", func(t *testing.T) {
		account := &domain.Account{
			ID:          uuid.New(),
			ExternalID:  testutil.RandomExternalID(),
			AccountType: domain.AccountTypeUser,
			Name:        "Test User",
		}
		require.NoError(t, repo.Create(ctx, account))

		found, err := repo.GetByID(ctx, account.ID)
		require.NoError(t, err)
		assert.Equal(t, account.ID, found.ID)
		assert.Equal(t, account.ExternalID, found.ExternalID)
		assert.Equal(t, account.Name, found.Name)
	})

	t.Run("not found", func(t *testing.T) {
		_, err := repo.GetByID(ctx, uuid.New())
		assert.ErrorIs(t, err, domain.ErrAccountNotFound)
	})
}

func TestAccountRepo_GetByExternalID(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, testDB.TruncateTables(ctx))
	fixtures := testutil.SetupFixtures(t, testDB.DB)
	_ = fixtures

	repo := repository.NewAccountRepository(testDB.DB)

	t.Run("found", func(t *testing.T) {
		externalID := testutil.RandomExternalID()
		account := &domain.Account{
			ID:          uuid.New(),
			ExternalID:  externalID,
			AccountType: domain.AccountTypeUser,
			Name:        "Test User",
		}
		require.NoError(t, repo.Create(ctx, account))

		found, err := repo.GetByExternalID(ctx, externalID)
		require.NoError(t, err)
		assert.Equal(t, account.ID, found.ID)
	})

	t.Run("not found", func(t *testing.T) {
		_, err := repo.GetByExternalID(ctx, "nonexistent")
		assert.ErrorIs(t, err, domain.ErrAccountNotFound)
	})
}

func TestAccountRepo_List(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, testDB.TruncateTables(ctx))
	fixtures := testutil.SetupFixtures(t, testDB.DB)
	_ = fixtures

	repo := repository.NewAccountRepository(testDB.DB)

	// Create test accounts
	for i := 0; i < 5; i++ {
		account := &domain.Account{
			ID:          uuid.New(),
			ExternalID:  testutil.RandomExternalID(),
			AccountType: domain.AccountTypeUser,
			Name:        "User " + string(rune('A'+i)),
		}
		require.NoError(t, repo.Create(ctx, account))
		time.Sleep(10 * time.Millisecond) // Ensure different created_at
	}

	t.Run("pagination", func(t *testing.T) {
		// Get first page
		accounts, err := repo.List(ctx, 3, 0)
		require.NoError(t, err)
		assert.Len(t, accounts, 3)

		// Get second page (with 5 user accounts + 2 system = 7 total, offset 3 should give 3 more)
		accounts2, err := repo.List(ctx, 3, 3)
		require.NoError(t, err)
		assert.Len(t, accounts2, 3)

		// Get third page (remaining 1 account)
		accounts3, err := repo.List(ctx, 3, 6)
		require.NoError(t, err)
		assert.Len(t, accounts3, 1)
	})
}

func TestAccountRepo_GetSystemAccount(t *testing.T) {
	ctx := context.Background()
	require.NoError(t, testDB.TruncateTables(ctx))
	fixtures := testutil.SetupFixtures(t, testDB.DB)

	repo := repository.NewAccountRepository(testDB.DB)

	t.Run("treasury", func(t *testing.T) {
		account, err := repo.GetSystemAccount(ctx, domain.SystemAccountTreasury)
		require.NoError(t, err)
		assert.Equal(t, fixtures.Treasury.ID, account.ID)
		assert.Equal(t, domain.AccountTypeSystem, account.AccountType)
	})

	t.Run("revenue", func(t *testing.T) {
		account, err := repo.GetSystemAccount(ctx, domain.SystemAccountRevenue)
		require.NoError(t, err)
		assert.Equal(t, fixtures.Revenue.ID, account.ID)
	})

	t.Run("not found", func(t *testing.T) {
		_, err := repo.GetSystemAccount(ctx, "NONEXISTENT_SYSTEM")
		assert.ErrorIs(t, err, domain.ErrAccountNotFound)
	})
}
