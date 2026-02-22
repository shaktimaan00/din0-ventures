---
type: "always_apply"
---

# Coding Standards

> **Project**: Dino Ventures Wallet Service  
> **Language**: Go 1.22+  
> **Last Updated**: 2026-02-21

---

## Table of Contents

1. [Mandatory Principles](#1-mandatory-principles)
2. [Naming Conventions](#2-naming-conventions)
3. [Package Organization](#3-package-organization)
4. [Error Handling](#4-error-handling)
5. [Database Patterns](#5-database-patterns)
6. [Testing Requirements](#6-testing-requirements)
7. [Documentation Requirements](#7-documentation-requirements)
8. [Code Examples](#8-code-examples)

---

## 1. Mandatory Principles

These principles are **non-negotiable** and must be followed in all code:

### 1.1 Code Reuse (Extract Common Logic)

**Principle**: Extract repeated logic into reusable functions, methods, or packages.

```go
// ❌ BAD: Duplicated validation logic
func CreateTopUp(req TopUpRequest) error {
    if req.Amount.LessThanOrEqual(decimal.Zero) {
        return ErrInvalidAmount
    }
    // ... rest of logic
}

func CreateBonus(req BonusRequest) error {
    if req.Amount.LessThanOrEqual(decimal.Zero) {
        return ErrInvalidAmount
    }
    // ... rest of logic
}

// ✅ GOOD: Extracted into reusable function
func ValidatePositiveAmount(amount decimal.Decimal) error {
    if amount.LessThanOrEqual(decimal.Zero) {
        return ErrInvalidAmount
    }
    return nil
}

func CreateTopUp(req TopUpRequest) error {
    if err := ValidatePositiveAmount(req.Amount); err != nil {
        return err
    }
    // ... rest of logic
}
```

### 1.2 DRY (Don't Repeat Yourself)

**Principle**: Zero tolerance for code duplication. If you write similar code twice, refactor.

**Indicators of DRY violation**:
- Copy-pasting code blocks
- Similar functions with minor variations
- Repeated SQL query patterns
- Duplicate validation logic

### 1.3 No Workarounds

**Principle**: All solutions must be proper, production-grade implementations.

```go
// ❌ BAD: Workaround with TODO
func GetBalance(accountID uuid.UUID) (decimal.Decimal, error) {
    // TODO: Fix this hack later
    time.Sleep(100 * time.Millisecond) // "fixes" race condition
    return queryBalance(accountID)
}

// ✅ GOOD: Proper solution
func GetBalance(ctx context.Context, tx *sql.Tx, accountID uuid.UUID) (decimal.Decimal, error) {
    query := `SELECT available_balance FROM balances WHERE account_id = $1 FOR UPDATE`
    var balance decimal.Decimal
    err := tx.QueryRowContext(ctx, query, accountID).Scan(&balance)
    return balance, err
}
```

### 1.4 Efficiency

**Principle**: Optimize for performance and resource usage.

```go
// ❌ BAD: N+1 query pattern
func GetAccountBalances(accountIDs []uuid.UUID) (map[uuid.UUID][]Balance, error) {
    result := make(map[uuid.UUID][]Balance)
    for _, id := range accountIDs {
        balances, _ := repo.GetBalancesByAccount(id) // N queries!
        result[id] = balances
    }
    return result, nil
}

// ✅ GOOD: Single batch query
func GetAccountBalances(accountIDs []uuid.UUID) (map[uuid.UUID][]Balance, error) {
    query := `SELECT * FROM balances WHERE account_id = ANY($1)`
    rows, err := db.Query(query, pq.Array(accountIDs))
    // ... process all rows in one query
}
```

### 1.5 No Duplicate Functions

**Principle**: Consolidate similar functionality into single, parameterized functions.

```go
// ❌ BAD: Separate functions for each transaction type
func ProcessTopUp(accountID uuid.UUID, amount decimal.Decimal) error { ... }
func ProcessBonus(accountID uuid.UUID, amount decimal.Decimal) error { ... }
func ProcessSpend(accountID uuid.UUID, amount decimal.Decimal) error { ... }

// ✅ GOOD: Single function with type parameter
type TransactionType string
const (
    TxTypeTopUp TransactionType = "TOP_UP"
    TxTypeBonus TransactionType = "BONUS"
    TxTypeSpend TransactionType = "SPEND"
)

func ProcessTransaction(txType TransactionType, accountID uuid.UUID, amount decimal.Decimal) error {
    config := getTransactionConfig(txType)
    return executeTransaction(config, accountID, amount)
}
```

---

## 2. Naming Conventions

### 2.1 Variables

| Type | Convention | Example |
|------|------------|---------|
| Local variables | camelCase | `accountID`, `balanceAmount` |
| Package-level vars | camelCase (unexported) | `defaultTimeout` |
| Exported vars | PascalCase | `DefaultConfig` |
| Constants | PascalCase | `MaxRetries`, `StatusCompleted` |
| Acronyms | ALL CAPS in middle, Title at start | `accountID`, `HTTPClient`, `userID` |

### 2.2 Functions and Methods

```go
// Exported: PascalCase, verb-first for actions
func CreateAccount(ctx context.Context, req CreateAccountRequest) (*Account, error)
func GetBalanceByID(ctx context.Context, id uuid.UUID) (*Balance, error)
func ValidateAmount(amount decimal.Decimal) error

// Unexported: camelCase
func buildQuery(filters ...Filter) string
func mapRowToAccount(row *sql.Row) (*Account, error)
```

### 2.3 Interfaces

```go
// Single-method interfaces: method name + "er"
type Reader interface {
    Read(p []byte) (n int, err error)
}

// Multi-method interfaces: descriptive noun
type AccountRepository interface {
    Create(ctx context.Context, account *Account) error
    GetByID(ctx context.Context, id uuid.UUID) (*Account, error)
    Update(ctx context.Context, account *Account) error
}
```

### 2.4 Packages

- **Lowercase only**: `repository`, `handler`, `middleware`
- **Single word preferred**: `config` not `configuration`
- **No underscores or hyphens**: `assettype` not `asset_type`
- **Avoid generic names**: `util`, `common`, `helpers` (be specific)

---

## 3. Package Organization

### 3.1 Project Structure

```
internal/
├── config/          # Configuration loading and validation
├── domain/          # Domain models (no external dependencies)
├── repository/      # Data access layer (interfaces + implementations)
├── service/         # Business logic layer
├── handler/         # HTTP handlers (Gin)
├── middleware/      # HTTP middleware
└── database/        # Database connection and utilities
```

### 3.2 Dependency Rules

```
handler → service → repository → database
    ↓         ↓           ↓
  domain    domain      domain
```

- **domain**: No dependencies on other internal packages
- **repository**: Depends only on domain and database
- **service**: Depends on domain and repository interfaces
- **handler**: Depends on service and domain

### 3.3 Import Organization

```go
import (
    // Standard library (alphabetical)
    "context"
    "database/sql"
    "fmt"
    "time"
    
    // External packages (alphabetical)
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
    "github.com/shopspring/decimal"
    
    // Internal packages (alphabetical)
    "github.com/dinoventures/wallet-service/internal/domain"
    "github.com/dinoventures/wallet-service/internal/repository"
)
```

---

## 4. Error Handling

### 4.1 Error Definition

Define domain-specific errors in `internal/domain/errors.go`:

```go
package domain

import "errors"

// Sentinel errors for comparison
var (
    ErrAccountNotFound       = errors.New("account not found")
    ErrAssetTypeNotFound     = errors.New("asset type not found")
    ErrInsufficientFunds     = errors.New("insufficient funds")
    ErrInvalidAmount         = errors.New("amount must be positive")
    ErrDuplicateIdempotency  = errors.New("duplicate idempotency key")
    ErrTransactionInProgress = errors.New("transaction already in progress")
    ErrConcurrencyConflict   = errors.New("concurrent modification detected")
)

// Wrapped errors for additional context
type ValidationError struct {
    Field   string
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation error on %s: %s", e.Field, e.Message)
}
```

### 4.2 Error Handling Patterns

```go
// ✅ GOOD: Wrap errors with context
func (r *AccountRepo) GetByID(ctx context.Context, id uuid.UUID) (*Account, error) {
    account := &Account{}
    err := r.db.GetContext(ctx, account, "SELECT * FROM accounts WHERE id = $1", id)
    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return nil, domain.ErrAccountNotFound
        }
        return nil, fmt.Errorf("failed to get account %s: %w", id, err)
    }
    return account, nil
}

// ✅ GOOD: Check specific errors
func (h *Handler) handleError(c *gin.Context, err error) {
    switch {
    case errors.Is(err, domain.ErrAccountNotFound):
        c.JSON(http.StatusNotFound, ErrorResponse{Code: "NOT_FOUND", Message: err.Error()})
    case errors.Is(err, domain.ErrInsufficientFunds):
        c.JSON(http.StatusPaymentRequired, ErrorResponse{Code: "INSUFFICIENT_FUNDS", Message: err.Error()})
    case errors.Is(err, domain.ErrDuplicateIdempotency):
        c.JSON(http.StatusConflict, ErrorResponse{Code: "DUPLICATE_REQUEST", Message: err.Error()})
    default:
        c.JSON(http.StatusInternalServerError, ErrorResponse{Code: "INTERNAL_ERROR", Message: "an unexpected error occurred"})
    }
}
```

### 4.3 Error Rules

1. **Always handle errors**: Never ignore returned errors
2. **Wrap with context**: Use `fmt.Errorf("context: %w", err)`
3. **Use sentinel errors**: For errors that callers need to check
4. **Don't log AND return**: Choose one, avoid duplicate logging
5. **Fail fast**: Return errors early, avoid nested if-else

---

## 5. Database Patterns

### 5.1 Transaction Pattern

```go
// ✅ GOOD: Transaction helper function
func (r *Repository) WithTransaction(ctx context.Context, fn func(tx *sqlx.Tx) error) error {
    tx, err := r.db.BeginTxx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
    if err != nil {
        return fmt.Errorf("failed to begin transaction: %w", err)
    }

    defer func() {
        if p := recover(); p != nil {
            tx.Rollback()
            panic(p) // Re-throw after rollback
        }
    }()

    if err := fn(tx); err != nil {
        if rbErr := tx.Rollback(); rbErr != nil {
            return fmt.Errorf("rollback failed: %v, original error: %w", rbErr, err)
        }
        return err
    }

    if err := tx.Commit(); err != nil {
        return fmt.Errorf("failed to commit transaction: %w", err)
    }
    return nil
}
```

### 5.2 Locking Pattern

```go
// ✅ GOOD: Consistent lock ordering
func (r *BalanceRepo) LockBalancesForUpdate(ctx context.Context, tx *sqlx.Tx, accountIDs []uuid.UUID) ([]Balance, error) {
    // Sort IDs to prevent deadlocks
    sort.Slice(accountIDs, func(i, j int) bool {
        return accountIDs[i].String() < accountIDs[j].String()
    })

    query := `
        SELECT id, account_id, asset_type_id, available_balance, version
        FROM balances
        WHERE account_id = ANY($1)
        ORDER BY account_id
        FOR UPDATE
    `

    var balances []Balance
    err := tx.SelectContext(ctx, &balances, query, pq.Array(accountIDs))
    return balances, err
}
```

### 5.3 Query Patterns

```go
// ✅ GOOD: Use sqlx named queries for clarity
const createLedgerEntry = `
    INSERT INTO ledger_entries (id, transaction_id, account_id, asset_type_id, entry_type, amount, balance_after)
    VALUES (:id, :transaction_id, :account_id, :asset_type_id, :entry_type, :amount, :balance_after)
`

func (r *LedgerRepo) CreateEntry(ctx context.Context, tx *sqlx.Tx, entry *LedgerEntry) error {
    _, err := tx.NamedExecContext(ctx, createLedgerEntry, entry)
    return err
}
```

---

## 6. Testing Requirements

### 6.1 Test Coverage Requirements

| Package | Minimum Coverage | Focus Areas |
|---------|-----------------|-------------|
| `service` | 80% | All transaction flows, error cases |
| `repository` | 70% | CRUD operations, constraints |
| `handler` | 70% | Request validation, error responses |

### 6.2 Test File Naming

```
account_repo.go       → account_repo_test.go
transaction_service.go → transaction_service_test.go
```

### 6.3 Test Structure

```go
func TestTransactionService_Spend(t *testing.T) {
    // Arrange
    ctx := context.Background()
    service := setupTestService(t)
    account := createTestAccount(t, service)
    topUpAccount(t, service, account.ID, decimal.NewFromInt(100))

    // Act
    result, err := service.Spend(ctx, SpendRequest{
        AccountID:   account.ID,
        AssetType:   "GOLD_COINS",
        Amount:      decimal.NewFromInt(50),
        IdempotencyKey: "test-spend-1",
    })

    // Assert
    require.NoError(t, err)
    assert.Equal(t, "COMPLETED", result.Status)
    assert.Equal(t, decimal.NewFromInt(50).String(), result.NewBalance.String())
}

func TestTransactionService_Spend_InsufficientFunds(t *testing.T) {
    // Arrange
    ctx := context.Background()
    service := setupTestService(t)
    account := createTestAccount(t, service)
    // No top-up, balance is 0

    // Act
    _, err := service.Spend(ctx, SpendRequest{
        AccountID:   account.ID,
        AssetType:   "GOLD_COINS",
        Amount:      decimal.NewFromInt(50),
        IdempotencyKey: "test-spend-2",
    })

    // Assert
    require.Error(t, err)
    assert.True(t, errors.Is(err, domain.ErrInsufficientFunds))
}
```

### 6.4 Table-Driven Tests

```go
func TestValidateAmount(t *testing.T) {
    tests := []struct {
        name    string
        amount  decimal.Decimal
        wantErr error
    }{
        {"positive amount", decimal.NewFromInt(100), nil},
        {"zero amount", decimal.Zero, domain.ErrInvalidAmount},
        {"negative amount", decimal.NewFromInt(-50), domain.ErrInvalidAmount},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := ValidateAmount(tt.amount)
            if tt.wantErr != nil {
                assert.ErrorIs(t, err, tt.wantErr)
            } else {
                assert.NoError(t, err)
            }
        })
    }
}
```

---

## 7. Documentation Requirements

### 7.1 Package Documentation

Every package must have a `doc.go` file:

```go
// Package service implements the business logic for the wallet service.
//
// The main components are:
//   - TransactionService: Handles top-up, bonus, and spend operations
//   - AccountService: Manages account creation and queries
//
// Concurrency is handled through pessimistic locking at the database level.
// All operations support idempotency through unique transaction keys.
package service
```

### 7.2 Function Documentation

```go
// CreateTransaction processes a financial transaction atomically.
//
// It performs the following steps:
//  1. Validates the idempotency key
//  2. Acquires locks on affected accounts (in sorted order)
//  3. Validates sufficient balance for spend operations
//  4. Creates ledger entries (double-entry)
//  5. Updates account balances
//
// Returns ErrInsufficientFunds if the account lacks sufficient balance.
// Returns ErrDuplicateIdempotency if the idempotency key was already used.
func (s *TransactionService) CreateTransaction(ctx context.Context, req TransactionRequest) (*TransactionResult, error) {
    // ...
}
```

### 7.3 Struct Documentation

```go
// Balance represents the current balance of a specific asset type for an account.
// The Version field is used for optimistic locking to detect concurrent modifications.
type Balance struct {
    ID               uuid.UUID       `db:"id" json:"id"`
    AccountID        uuid.UUID       `db:"account_id" json:"account_id"`
    AssetTypeID      uuid.UUID       `db:"asset_type_id" json:"asset_type_id"`
    AvailableBalance decimal.Decimal `db:"available_balance" json:"available_balance"`
    Version          int64           `db:"version" json:"-"`  // Used for optimistic locking
    UpdatedAt        time.Time       `db:"updated_at" json:"updated_at"`
}
```

---

## 8. Code Examples

### 8.1 Complete Handler Example

```go
// internal/handler/transaction_handler.go
package handler

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "github.com/dinoventures/wallet-service/internal/domain"
    "github.com/dinoventures/wallet-service/internal/service"
)

type TransactionHandler struct {
    txService *service.TransactionService
}

func NewTransactionHandler(txService *service.TransactionService) *TransactionHandler {
    return &TransactionHandler{txService: txService}
}

// TopUp handles credit top-up requests.
// @Summary Top up user account
// @Tags transactions
// @Accept json
// @Produce json
// @Param Idempotency-Key header string true "Unique request identifier"
// @Param request body TopUpRequest true "Top-up details"
// @Success 201 {object} TransactionResponse
// @Failure 400 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Router /api/v1/transactions/topup [post]
func (h *TransactionHandler) TopUp(c *gin.Context) {
    var req TopUpRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, NewValidationError(err))
        return
    }

    idempotencyKey := c.GetHeader("Idempotency-Key")
    if idempotencyKey == "" {
        c.JSON(http.StatusBadRequest, ErrorResponse{
            Code:    "MISSING_IDEMPOTENCY_KEY",
            Message: "Idempotency-Key header is required",
        })
        return
    }

    result, err := h.txService.TopUp(c.Request.Context(), service.TopUpInput{
        AccountID:      req.AccountID,
        AssetType:      req.AssetType,
        Amount:         req.Amount,
        IdempotencyKey: idempotencyKey,
        Reference:      req.PaymentReference,
    })

    if err != nil {
        h.handleError(c, err)
        return
    }

    c.JSON(http.StatusCreated, mapToTransactionResponse(result))
}

func (h *TransactionHandler) handleError(c *gin.Context, err error) {
    // Error handling as shown in section 4.2
}
```

### 8.2 Complete Service Example

```go
// internal/service/transaction_service.go
package service

import (
    "context"
    "fmt"

    "github.com/google/uuid"
    "github.com/shopspring/decimal"
    "github.com/dinoventures/wallet-service/internal/domain"
    "github.com/dinoventures/wallet-service/internal/repository"
)

type TransactionService struct {
    txRepo      repository.TransactionRepository
    balanceRepo repository.BalanceRepository
    ledgerRepo  repository.LedgerRepository
    accountRepo repository.AccountRepository
}

func NewTransactionService(
    txRepo repository.TransactionRepository,
    balanceRepo repository.BalanceRepository,
    ledgerRepo repository.LedgerRepository,
    accountRepo repository.AccountRepository,
) *TransactionService {
    return &TransactionService{
        txRepo:      txRepo,
        balanceRepo: balanceRepo,
        ledgerRepo:  ledgerRepo,
        accountRepo: accountRepo,
    }
}

// TopUp processes a credit top-up, transferring from Treasury to User account.
func (s *TransactionService) TopUp(ctx context.Context, input TopUpInput) (*TransactionResult, error) {
    if err := input.Validate(); err != nil {
        return nil, err
    }

    return s.processTransaction(ctx, domain.TxTypeTopUp, input.AccountID, input.AssetType, input.Amount, input.IdempotencyKey, input.Reference)
}

// processTransaction is the core transaction processing logic.
// It handles idempotency, locking, ledger entries, and balance updates.
func (s *TransactionService) processTransaction(
    ctx context.Context,
    txType domain.TransactionType,
    userAccountID uuid.UUID,
    assetType string,
    amount decimal.Decimal,
    idempotencyKey string,
    reference string,
) (*TransactionResult, error) {
    // Check idempotency
    existing, err := s.txRepo.GetByIdempotencyKey(ctx, idempotencyKey)
    if err == nil {
        return mapToResult(existing), nil // Already processed
    }
    if !errors.Is(err, domain.ErrTransactionNotFound) {
        return nil, fmt.Errorf("idempotency check failed: %w", err)
    }

    // Determine source and destination based on transaction type
    sourceID, destID := s.resolveAccounts(txType, userAccountID)

    // Execute in transaction with locking
    var result *TransactionResult
    err = s.balanceRepo.WithTransaction(ctx, func(tx repository.Tx) error {
        // Lock accounts in consistent order
        balances, err := s.balanceRepo.LockForUpdate(ctx, tx, []uuid.UUID{sourceID, destID}, assetType)
        if err != nil {
            return err
        }

        // Validate sufficient balance for spend
        if txType == domain.TxTypeSpend {
            if balances[sourceID].LessThan(amount) {
                return domain.ErrInsufficientFunds
            }
        }

        // Create transaction record
        txn := &domain.Transaction{
            ID:             uuid.New(),
            IdempotencyKey: idempotencyKey,
            Type:           txType,
            Status:         domain.StatusCompleted,
            Reference:      reference,
        }
        if err := s.txRepo.Create(ctx, tx, txn); err != nil {
            return err
        }

        // Create double-entry ledger
        if err := s.createLedgerEntries(ctx, tx, txn, sourceID, destID, assetType, amount, balances); err != nil {
            return err
        }

        // Update balances
        if err := s.balanceRepo.Debit(ctx, tx, sourceID, assetType, amount); err != nil {
            return err
        }
        if err := s.balanceRepo.Credit(ctx, tx, destID, assetType, amount); err != nil {
            return err
        }

        result = &TransactionResult{
            ID:         txn.ID,
            Status:     string(txn.Status),
            NewBalance: balances[userAccountID].Add(s.balanceDelta(txType, amount)),
        }
        return nil
    })

    return result, err
}
```

---

## Enforcement

### Pre-commit Checks

The following checks must pass before code can be committed:

1. **`go fmt`**: Code must be formatted
2. **`go vet`**: No static analysis warnings
3. **`golangci-lint`**: Passes all configured linters
4. **Tests**: All tests pass
5. **Coverage**: Meets minimum thresholds

### Code Review Checklist

- [ ] No code duplication (DRY principle)
- [ ] Functions extracted for reuse where applicable
- [ ] No workarounds or hacks
- [ ] Errors properly wrapped with context
- [ ] Database transactions use consistent locking order
- [ ] Tests cover happy path and error cases
- [ ] Documentation added for public functions

---

*Document End - Last Updated: 2026-02-21*
```

