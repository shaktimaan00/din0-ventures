# Wallet Service Implementation Plan

> **Project**: Dino Ventures Wallet Service  
> **Version**: 1.0.0  
> **Last Updated**: 2026-02-21  
> **Status**: Planning Phase

---

## Progress Tracker

| Phase | Status | Progress | Started | Completed |
|-------|--------|----------|---------|-----------|
| Phase 1: Foundation | ⬜ TODO | 0/6 | - | - |
| Phase 2: Core Domain | ⬜ TODO | 0/8 | - | - |
| Phase 3: API Layer | ⬜ TODO | 0/6 | - | - |
| Phase 4: Testing | ⬜ TODO | 0/5 | - | - |
| Phase 5: Production Readiness | ⬜ TODO | 0/5 | - | - |
| Phase 6: Bonus Features | ⬜ TODO | 0/4 | - | - |

**Overall Progress**: 0/34 tasks completed (0%)

### Recent Updates
- `2026-02-21`: Initial plan created

---

## Table of Contents

1. [Requirements Assessment](#1-requirements-assessment)
2. [Tech Stack](#2-tech-stack)
3. [Database Schema Design](#3-database-schema-design)
4. [Concurrency & Idempotency Strategies](#4-concurrency--idempotency-strategies)
5. [API Design](#5-api-design)
6. [Implementation Roadmap](#6-implementation-roadmap)
7. [Architectural Decisions](#7-architectural-decisions)

---

## 1. Requirements Assessment

### 1.1 Problem Statement Summary

Build a wallet service for a high-traffic gaming/loyalty platform that:
- Tracks user balances of application-specific credits (Gold Coins, Diamonds, Loyalty Points)
- Operates as a closed-loop system (no P2P transfers)
- Ensures data integrity under all conditions
- Handles concurrent requests without data corruption

### 1.2 Core Requirements

| ID | Requirement | Priority | Complexity |
|----|-------------|----------|------------|
| R1 | Asset type management (Gold Coins, Diamonds, etc.) | High | Low |
| R2 | System accounts (Treasury, Revenue) | High | Low |
| R3 | User accounts with multi-asset balances | High | Medium |
| R4 | Top-up transaction flow | Critical | Medium |
| R5 | Bonus/Incentive transaction flow | Critical | Medium |
| R6 | Spend/Purchase transaction flow | Critical | Medium |
| R7 | Concurrency handling (race conditions) | Critical | High |
| R8 | Idempotency for all operations | Critical | High |
| R9 | No negative balances | Critical | Medium |
| R10 | Complete audit trail | High | Medium |

### 1.3 Challenges & Risks

| Challenge | Risk Level | Mitigation Strategy |
|-----------|------------|---------------------|
| Lost Update Problem | 🔴 High | Pessimistic locking with SELECT FOR UPDATE |
| Phantom Reads | 🔴 High | SERIALIZABLE isolation or row-level locks |
| Deadlocks | 🟡 Medium | Consistent lock ordering by account ID |
| Duplicate Transactions | 🔴 High | Idempotency keys with unique constraints |
| Negative Balance Race | 🔴 High | DB CHECK constraint + application validation |
| Connection Pool Exhaustion | 🟡 Medium | Proper pool sizing, query optimization |

---

## 2. Tech Stack

### 2.1 Core Technologies

| Component | Technology | Version | Justification |
|-----------|------------|---------|---------------|
| **Language** | Go | 1.22+ | Excellent concurrency, type safety, performance |
| **HTTP Framework** | Gin | v1.9+ | Fast router, middleware support, production-ready |
| **Database** | PostgreSQL | 15+ | ACID compliance, row-level locking, CHECK constraints |
| **Migrations** | golang-migrate | v4 | Version-controlled schema changes |
| **SQL Library** | sqlx | v1.3+ | Type-safe queries without ORM overhead |
| **Validation** | go-playground/validator | v10 | Struct tag validation |
| **Configuration** | Viper | v1.18+ | Environment-based configuration |
| **UUID** | google/uuid | v1.6+ | UUID generation |
| **Decimal** | shopspring/decimal | v1.3+ | Precise decimal arithmetic |

### 2.2 Development & Operations

| Component | Technology | Purpose |
|-----------|------------|---------|
| **Containerization** | Docker + docker-compose | Consistent environments |
| **Testing** | testify | Assertions and mocking |
| **Integration Tests** | testcontainers-go | Real PostgreSQL for tests |
| **Linting** | golangci-lint | Code quality enforcement |
| **API Docs** | Swagger/OpenAPI | API documentation |

### 2.3 Why Go over Alternatives?

| Feature | Go | Node.js | Java |
|---------|-----|---------|------|
| Concurrency Model | Goroutines (lightweight) | Event loop (single-threaded) | Threads (heavy) |
| Memory Footprint | ~10MB | ~50MB+ | ~100MB+ |
| Type Safety | Compile-time | Runtime (TS helps) | Compile-time |
| Startup Time | ~10ms | ~500ms | ~2s |
| Financial Systems | Excellent | Good | Excellent |

---

## 3. Database Schema Design

### 3.1 Design Principles

1. **Double-Entry Ledger**: Every transaction creates balanced DEBIT/CREDIT entries
2. **Materialized Balances**: `balances` table for O(1) reads, reconcilable from ledger
3. **Immutable Audit Log**: `ledger_entries` are append-only (no UPDATE/DELETE)
4. **Constraint Enforcement**: Database-level CHECK on `balance >= 0`
5. **Idempotency Built-in**: Unique constraints on idempotency keys

### 3.2 Entity Relationship Diagram

```
┌─────────────────┐       ┌─────────────────┐
│   asset_types   │       │    accounts     │
├─────────────────┤       ├─────────────────┤
│ id (PK)         │       │ id (PK)         │
│ code (UK)       │       │ external_id (UK)│
│ name            │       │ account_type    │
│ description     │       │ name            │
│ is_active       │       │ created_at      │
│ created_at      │       └────────┬────────┘
└────────┬────────┘                │
         │                         │
         │    ┌────────────────────┴────────────────────┐
         │    │                                         │
         ▼    ▼                                         ▼
┌─────────────────────────┐              ┌─────────────────────────┐
│       balances          │              │     transactions        │
├─────────────────────────┤              ├─────────────────────────┤
│ id (PK)                 │              │ id (PK)                 │
│ account_id (FK)         │              │ idempotency_key (UK)    │
│ asset_type_id (FK)      │              │ transaction_type        │
│ available_balance       │              │ status                  │
│ version                 │              │ reference               │
│ updated_at              │              │ metadata (JSONB)        │
│ UK(account_id,asset_id) │              │ created_at              │
│ CHECK(balance >= 0)     │              └───────────┬─────────────┘
└─────────────────────────┘                          │
                                                     │
                                                     ▼
                                    ┌─────────────────────────────┐
                                    │       ledger_entries        │
                                    ├─────────────────────────────┤
                                    │ id (PK)                     │
                                    │ transaction_id (FK)         │
                                    │ account_id (FK)             │
                                    │ asset_type_id (FK)          │
                                    │ entry_type (DEBIT/CREDIT)   │
                                    │ amount                      │
                                    │ balance_after               │
                                    │ created_at                  │
                                    └─────────────────────────────┘
```

### 3.3 Table Definitions

#### asset_types
```sql
CREATE TABLE asset_types (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

#### accounts
```sql
CREATE TABLE accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    external_id VARCHAR(255) NOT NULL UNIQUE,  -- For idempotent creation
    account_type VARCHAR(20) NOT NULL CHECK (account_type IN ('USER', 'SYSTEM')),
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

#### balances
```sql
CREATE TABLE balances (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id UUID NOT NULL REFERENCES accounts(id),
    asset_type_id UUID NOT NULL REFERENCES asset_types(id),
    available_balance DECIMAL(20,8) NOT NULL DEFAULT 0,
    version BIGINT NOT NULL DEFAULT 1,  -- Optimistic locking
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(account_id, asset_type_id),
    CONSTRAINT positive_balance CHECK (available_balance >= 0)
);
```

#### transactions
```sql
CREATE TABLE transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    idempotency_key VARCHAR(255) NOT NULL UNIQUE,
    transaction_type VARCHAR(20) NOT NULL CHECK (transaction_type IN ('TOP_UP', 'BONUS', 'SPEND')),
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'COMPLETED', 'FAILED')),
    reference TEXT,
    metadata JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ
);
CREATE INDEX idx_transactions_created_at ON transactions(created_at DESC);
```

#### ledger_entries
```sql
CREATE TABLE ledger_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id UUID NOT NULL REFERENCES transactions(id),
    account_id UUID NOT NULL REFERENCES accounts(id),
    asset_type_id UUID NOT NULL REFERENCES asset_types(id),
    entry_type VARCHAR(10) NOT NULL CHECK (entry_type IN ('DEBIT', 'CREDIT')),
    amount DECIMAL(20,8) NOT NULL CHECK (amount > 0),
    balance_after DECIMAL(20,8) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_ledger_entries_account ON ledger_entries(account_id, created_at DESC);
CREATE INDEX idx_ledger_entries_transaction ON ledger_entries(transaction_id);
```

---

## 4. Concurrency & Idempotency Strategies

### 4.1 The Concurrency Problem

**Scenario**: User has 100 Gold Coins, two concurrent requests to spend 80 coins each.

```
Thread A                          Thread B
─────────────────────────────────────────────────────────
BEGIN                             BEGIN
SELECT balance → 100              SELECT balance → 100
CHECK 100 >= 80 ✓                 CHECK 100 >= 80 ✓
UPDATE balance = 20               UPDATE balance = 20
COMMIT                            COMMIT
─────────────────────────────────────────────────────────
Result: User spent 160 coins but only had 100!
```

### 4.2 Multi-Layer Defense Strategy

#### Layer 1: Pessimistic Locking (Primary)

```sql
-- Lock rows in consistent order to prevent deadlocks
BEGIN;
SELECT * FROM balances
WHERE account_id IN ($1, $2)
ORDER BY account_id ASC
FOR UPDATE;

-- Now safe to read and update
UPDATE balances SET available_balance = available_balance - $amount WHERE ...;
COMMIT;
```

#### Layer 2: Optimistic Locking (Backup)

```sql
UPDATE balances
SET available_balance = available_balance - $1,
    version = version + 1,
    updated_at = NOW()
WHERE id = $2 AND version = $3;

-- Check: rows_affected must equal 1
-- If 0, another transaction modified the row → RETRY
```

#### Layer 3: Database Constraints (Last Defense)

```sql
CONSTRAINT positive_balance CHECK (available_balance >= 0)
```

Even if application logic fails, the database will reject negative balances.

### 4.3 Deadlock Prevention

**Problem**: Thread A locks Account 1 then Account 2; Thread B locks Account 2 then Account 1 → Deadlock.

**Solution**: Always acquire locks in ascending account ID order.

```go
func lockAccountsInOrder(ctx context.Context, tx *sql.Tx, accountIDs []uuid.UUID) error {
    // Sort account IDs to ensure consistent lock ordering
    sort.Slice(accountIDs, func(i, j int) bool {
        return accountIDs[i].String() < accountIDs[j].String()
    })

    query := `SELECT id FROM balances WHERE account_id = ANY($1) ORDER BY account_id FOR UPDATE`
    _, err := tx.ExecContext(ctx, query, pq.Array(accountIDs))
    return err
}
```

### 4.4 Idempotency Implementation

```
┌─────────────────────────────────────────────────────────────────────────┐
│                         Idempotency Flow                                │
├─────────────────────────────────────────────────────────────────────────┤
│                                                                         │
│   Request with Idempotency-Key: "abc-123"                               │
│                          │                                              │
│                          ▼                                              │
│   ┌─────────────────────────────────────────┐                           │
│   │ SELECT * FROM transactions              │                           │
│   │ WHERE idempotency_key = 'abc-123'       │                           │
│   └─────────────────────────────────────────┘                           │
│                          │                                              │
│          ┌───────────────┼───────────────┐                              │
│          ▼               ▼               ▼                              │
│   ┌─────────────┐ ┌─────────────┐ ┌─────────────┐                       │
│   │ NOT FOUND   │ │  PENDING    │ │  COMPLETED  │                       │
│   │             │ │             │ │             │                       │
│   │ Create new  │ │ Return 409  │ │ Return      │                       │
│   │ transaction │ │ Conflict    │ │ cached      │                       │
│   │ as PENDING  │ │ (in-flight) │ │ response    │                       │
│   └──────┬──────┘ └─────────────┘ └─────────────┘                       │
│          │                                                              │
│          ▼                                                              │
│   Execute transaction logic                                             │
│          │                                                              │
│          ▼                                                              │
│   Update status to COMPLETED                                            │
│          │                                                              │
│          ▼                                                              │
│   Return success response                                               │
│                                                                         │
└─────────────────────────────────────────────────────────────────────────┘
```

### 4.5 Configuration Parameters

```go
const (
    MaxRetries        = 3
    LockTimeout       = 5 * time.Second
    IdempotencyKeyTTL = 48 * time.Hour
)
```

---

## 5. API Design

### 5.1 Endpoint Overview

| Method | Endpoint | Description | Auth | Idempotent |
|--------|----------|-------------|------|------------|
| `POST` | `/api/v1/accounts` | Create account | ✓ | ✓ (external_id) |
| `GET` | `/api/v1/accounts/:id` | Get account details | ✓ | - |
| `GET` | `/api/v1/accounts/:id/balances` | Get all balances | ✓ | - |
| `GET` | `/api/v1/accounts/:id/balances/:asset` | Get specific balance | ✓ | - |
| `POST` | `/api/v1/transactions/topup` | Top-up credits | ✓ | ✓ |
| `POST` | `/api/v1/transactions/bonus` | Issue bonus | ✓ | ✓ |
| `POST` | `/api/v1/transactions/spend` | Spend credits | ✓ | ✓ |
| `GET` | `/api/v1/transactions/:id` | Get transaction | ✓ | - |
| `GET` | `/api/v1/accounts/:id/transactions` | Transaction history | ✓ | - |
| `GET` | `/health` | Health check | - | - |
| `GET` | `/ready` | Readiness check | - | - |

### 5.2 Request/Response Formats

#### Create Account
```http
POST /api/v1/accounts
Content-Type: application/json

{
  "external_id": "user_12345",
  "account_type": "USER",
  "name": "John Doe"
}
```

Response (201 Created):
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "external_id": "user_12345",
  "account_type": "USER",
  "name": "John Doe",
  "created_at": "2026-02-21T10:00:00Z"
}
```

#### Top-Up Transaction
```http
POST /api/v1/transactions/topup
Content-Type: application/json
Idempotency-Key: topup_order_789

{
  "account_id": "550e8400-e29b-41d4-a716-446655440000",
  "asset_type": "GOLD_COINS",
  "amount": "100.00",
  "payment_reference": "stripe_pi_123456"
}
```

Response (201 Created):
```json
{
  "id": "660e8400-e29b-41d4-a716-446655440001",
  "idempotency_key": "topup_order_789",
  "transaction_type": "TOP_UP",
  "status": "COMPLETED",
  "amount": "100.00",
  "asset_type": "GOLD_COINS",
  "account_id": "550e8400-e29b-41d4-a716-446655440000",
  "new_balance": "100.00",
  "created_at": "2026-02-21T10:01:00Z"
}
```

#### Spend Transaction
```http
POST /api/v1/transactions/spend
Content-Type: application/json
Idempotency-Key: purchase_item_456

{
  "account_id": "550e8400-e29b-41d4-a716-446655440000",
  "asset_type": "GOLD_COINS",
  "amount": "50.00",
  "item_reference": "sword_of_destiny"
}
```

Response (201 Created):
```json
{
  "id": "770e8400-e29b-41d4-a716-446655440002",
  "idempotency_key": "purchase_item_456",
  "transaction_type": "SPEND",
  "status": "COMPLETED",
  "amount": "50.00",
  "asset_type": "GOLD_COINS",
  "account_id": "550e8400-e29b-41d4-a716-446655440000",
  "new_balance": "50.00",
  "created_at": "2026-02-21T10:02:00Z"
}
```

### 5.3 Error Responses

| Code | Meaning | Example |
|------|---------|---------|
| 400 | Bad Request | Invalid JSON, missing required fields |
| 402 | Payment Required | Insufficient funds for spend |
| 404 | Not Found | Account or asset type not found |
| 409 | Conflict | Idempotency key in use (request in progress) |
| 422 | Unprocessable Entity | Business rule violation |
| 500 | Internal Server Error | Unexpected server error |

Error Response Format:
```json
{
  "error": {
    "code": "INSUFFICIENT_FUNDS",
    "message": "Account has insufficient balance for this transaction",
    "details": {
      "available": "30.00",
      "requested": "50.00",
      "asset_type": "GOLD_COINS"
    }
  }
}
```

---

## 6. Implementation Roadmap

### 6.1 Phase Overview

```
Phase 1: Foundation          ████████████░░░░░░░░  2 days   [CRITICAL]
Phase 2: Core Domain         ████████████░░░░░░░░  3 days   [CRITICAL]
Phase 3: API Layer           ████████░░░░░░░░░░░░  2 days   [HIGH]
Phase 4: Testing             ████████░░░░░░░░░░░░  2 days   [HIGH]
Phase 5: Production Ready    ████░░░░░░░░░░░░░░░░  1 day    [MEDIUM]
Phase 6: Bonus Features      ██░░░░░░░░░░░░░░░░░░  1+ days  [LOW]
                             ─────────────────────
                             Total: ~11 days
```

### 6.2 Phase Details

#### Phase 1: Foundation (Days 1-2)
- Project structure and Go modules
- Docker + docker-compose configuration
- PostgreSQL setup
- Database migrations
- Seed script with test data
- Configuration management

#### Phase 2: Core Domain (Days 3-5)
- Domain models (Account, Balance, Transaction, LedgerEntry)
- Repository interfaces and PostgreSQL implementations
- Transaction service with concurrency control
- Double-entry ledger logic
- Balance management with locking
- Error types and handling

#### Phase 3: API Layer (Days 6-7)
- HTTP handlers (Gin framework)
- Idempotency middleware
- Request validation
- Response formatting
- Error handling middleware
- API documentation

#### Phase 4: Testing (Days 8-9)
- Unit tests for services
- Integration tests with testcontainers
- Concurrency stress tests
- Idempotency verification tests
- API endpoint tests

#### Phase 5: Production Readiness (Day 10)
- Health check endpoints
- Structured logging (JSON)
- Graceful shutdown
- Configuration validation
- Performance tuning

#### Phase 6: Bonus Features (Days 11+)
- Cloud deployment (Railway/Fly.io)
- Prometheus metrics
- Rate limiting
- API versioning strategy

---

## 7. Architectural Decisions

### 7.1 Decision Log

| ID | Decision | Alternatives Considered | Rationale |
|----|----------|------------------------|-----------|
| AD-1 | Materialized balance table | Compute from ledger on read | O(1) reads critical for high traffic; can reconcile from ledger |
| AD-2 | Pessimistic locking (primary) | Optimistic only | Financial systems prefer blocking over retry storms |
| AD-3 | Synchronous transactions | Event-driven/async | Simpler model, immediate feedback, sufficient for scope |
| AD-4 | Monolithic architecture | Microservices | Single DB transaction scope, simpler deployment |
| AD-5 | PostgreSQL | CockroachDB, MongoDB | Battle-tested for financial, excellent locking primitives |
| AD-6 | Double-entry ledger | Single-entry | Complete audit trail, self-balancing, industry standard |
| AD-7 | Go language | Node.js, Java | Best concurrency model, low resource usage, type safety |

### 7.2 Key Invariants

The system MUST maintain these invariants at all times:

1. **Double-Entry Balance**: `SUM(DEBITS) = SUM(CREDITS)` for all completed transactions
2. **Non-Negative Balances**: No account balance may go below zero
3. **Transaction Atomicity**: Partial transactions never persist
4. **Idempotency Guarantee**: Same idempotency key always returns same result
5. **Immutable Ledger**: Ledger entries are never modified or deleted
6. **Consistent Ordering**: Lock acquisition follows deterministic order

### 7.3 Transaction Flow Diagrams

#### Top-Up Flow (User purchases credits)
```
    Treasury Account          User Account
    ────────────────          ────────────
         │                         │
         │   DEBIT (decrease)      │
         ├─────────────────────────┤
         │                         │   CREDIT (increase)
         │                         ├─────────────────────
         │                         │
    ────────────────          ────────────
    Balance: ∞ (system)       Balance: +Amount
```

#### Bonus Flow (System issues free credits)
```
    Revenue Account           User Account
    ───────────────           ────────────
         │                         │
         │   DEBIT (decrease)      │
         ├─────────────────────────┤
         │                         │   CREDIT (increase)
         │                         ├─────────────────────
         │                         │
    ───────────────           ────────────
    Balance: ∞ (system)       Balance: +Amount
```

#### Spend Flow (User spends credits)
```
    User Account              Revenue Account
    ────────────              ───────────────
         │                         │
         │   DEBIT (decrease)      │
         ├─────────────────────────┤
         │                         │   CREDIT (increase)
         │                         ├─────────────────────
         │                         │
    ────────────              ───────────────
    Balance: -Amount          Balance: +Amount
```

### 7.4 System Accounts

| Account | External ID | Purpose |
|---------|-------------|---------|
| Treasury | `SYSTEM_TREASURY` | Source for top-ups (unlimited balance conceptually) |
| Revenue | `SYSTEM_REVENUE` | Receives spent credits, source for bonuses |

### 7.5 Trade-offs Accepted

| Trade-off | Accepted Limitation | Benefit Gained |
|-----------|---------------------|----------------|
| Vertical scaling only | Cannot scale horizontally easily | Simpler transactions, no distributed locks |
| Lower throughput under contention | Locks block concurrent updates | Data integrity guaranteed |
| Synchronous only | No async processing | Simpler error handling, immediate feedback |
| Single region | No multi-region | Consistent transactions without CRDTs |

---

## Appendix A: Project Structure

```
dino_ventures/
├── cmd/
│   └── server/
│       └── main.go                 # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go               # Configuration management
│   ├── domain/
│   │   ├── account.go              # Account model
│   │   ├── asset_type.go           # Asset type model
│   │   ├── balance.go              # Balance model
│   │   ├── transaction.go          # Transaction model
│   │   ├── ledger_entry.go         # Ledger entry model
│   │   └── errors.go               # Domain errors
│   ├── repository/
│   │   ├── interfaces.go           # Repository interfaces
│   │   ├── account_repo.go         # Account repository
│   │   ├── balance_repo.go         # Balance repository
│   │   ├── transaction_repo.go     # Transaction repository
│   │   └── ledger_repo.go          # Ledger repository
│   ├── service/
│   │   ├── account_service.go      # Account business logic
│   │   ├── transaction_service.go  # Transaction business logic
│   │   └── ledger_service.go       # Ledger business logic
│   ├── handler/
│   │   ├── account_handler.go      # Account HTTP handlers
│   │   ├── transaction_handler.go  # Transaction HTTP handlers
│   │   └── health_handler.go       # Health check handlers
│   └── middleware/
│       ├── idempotency.go          # Idempotency middleware
│       ├── logging.go              # Request logging
│       └── recovery.go             # Panic recovery
├── migrations/
│   ├── 000001_init_schema.up.sql
│   └── 000001_init_schema.down.sql
├── scripts/
│   └── seed.sql                    # Seed data
├── docker-compose.yml
├── Dockerfile
├── Makefile
├── go.mod
├── go.sum
└── README.md
```

---

## Appendix B: Configuration

### Environment Variables

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `DATABASE_URL` | PostgreSQL connection string | - | Yes |
| `SERVER_PORT` | HTTP server port | `8080` | No |
| `LOG_LEVEL` | Logging level (debug/info/warn/error) | `info` | No |
| `DB_MAX_OPEN_CONNS` | Max open DB connections | `25` | No |
| `DB_MAX_IDLE_CONNS` | Max idle DB connections | `5` | No |
| `DB_CONN_MAX_LIFETIME` | Connection max lifetime | `5m` | No |
| `LOCK_TIMEOUT` | Database lock timeout | `5s` | No |

---

*Document End - Last Updated: 2026-02-21*

