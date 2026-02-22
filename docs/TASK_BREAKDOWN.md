# Task Breakdown

> **Project**: Dino Ventures Wallet Service
> **Version**: 1.0.0
> **Last Updated**: 2026-02-21

---

## Summary

| Phase | Tasks | Completed | Status |
|-------|-------|-----------|--------|
| Phase 1: Foundation | 6 | 6 | ✅ DONE |
| Phase 2: Core Domain | 8 | 8 | ✅ DONE |
| Phase 3: API Layer | 6 | 6 | ✅ DONE |
| Phase 4: Testing | 5 | 5 | ✅ DONE |
| Phase 5: Production Readiness | 5 | 5 | ✅ DONE |
| Phase 6: Bonus Features | 4 | 4 | ✅ DONE |
| **Total** | **34** | **34** | **100%** |

---

## Status Legend

| Symbol | Status | Description |
|--------|--------|-------------|
| ⬜ | TODO | Not started |
| 🔄 | IN_PROGRESS | Currently being worked on |
| ✅ | DONE | Completed and verified |
| ⏸️ | BLOCKED | Waiting on dependency |
| ❌ | CANCELLED | No longer needed |

---

## Phase 1: Foundation

**Objective**: Set up project infrastructure, database, and development environment.  
**Estimated Duration**: 2 days  
**Priority**: 🔴 CRITICAL

| Task ID | Task | Description | Effort | Dependencies | Status |
|---------|------|-------------|--------|--------------|--------|
| P1-T1 | Initialize Go Project | Create go.mod, directory structure, .gitignore | 0.5h | None | ✅ DONE |
| P1-T2 | Create Docker Configuration | Dockerfile, docker-compose.yml with PostgreSQL | 1h | P1-T1 | ✅ DONE |
| P1-T3 | Create Database Migrations | Schema for all 5 tables with constraints and indexes | 2h | P1-T2 | ✅ DONE |
| P1-T4 | Create Seed Script | Asset types, system accounts, test user accounts with balances | 1.5h | P1-T3 | ✅ DONE |
| P1-T5 | Configuration Management | Viper setup, environment variables, config struct | 1h | P1-T1 | ✅ DONE |
| P1-T6 | Database Connection Layer | Connection pool, health check, retry logic | 1.5h | P1-T2, P1-T5 | ✅ DONE |

### P1 Task Details

#### P1-T1: Initialize Go Project ✅
- [x] Create `go.mod` with module name `github.com/dinoventures/wallet-service`
- [x] Create directory structure (`cmd/`, `internal/`, `migrations/`, `scripts/`)
- [x] Create `.gitignore` for Go projects
- [x] Add initial `README.md`

#### P1-T2: Create Docker Configuration ✅
- [x] Create `Dockerfile` with multi-stage build
- [x] Create `docker-compose.yml` with:
  - PostgreSQL 15 service with volume persistence
  - App service with environment variables
  - Health checks for both services
- [x] Create `Makefile` with common commands

#### P1-T3: Create Database Migrations ✅
- [x] Install golang-migrate
- [x] Create `000001_init_schema.up.sql`:
  - `asset_types` table
  - `accounts` table
  - `balances` table with CHECK constraint
  - `transactions` table with idempotency key
  - `ledger_entries` table
  - All indexes
- [x] Create `000001_init_schema.down.sql`

#### P1-T4: Create Seed Script ✅
- [x] Create `scripts/seed.sql`:
  - Asset types: GOLD_COINS, DIAMONDS, LOYALTY_POINTS
  - System accounts: TREASURY, REVENUE
  - Test user accounts: user_alice, user_bob
  - Initial balances for test users

#### P1-T5: Configuration Management ✅
- [x] Create `internal/config/config.go`
- [x] Define Config struct with all environment variables
- [x] Add validation for required fields
- [x] Support `.env` file for local development

#### P1-T6: Database Connection Layer ✅
- [x] Create `internal/database/database.go`
- [x] Implement connection pool with sqlx
- [x] Configure pool size and timeouts
- [x] Implement Ping/health check function
- [x] Add graceful shutdown support

---

## Phase 2: Core Domain

**Objective**: Implement business logic, domain models, and repository layer.  
**Estimated Duration**: 3 days  
**Priority**: 🔴 CRITICAL

| Task ID | Task | Description | Effort | Dependencies | Status |
|---------|------|-------------|--------|--------------|--------|
| P2-T1 | Domain Models | Account, Balance, Transaction, LedgerEntry structs | 1.5h | P1-T1 | ✅ DONE |
| P2-T2 | Domain Errors | Custom error types for business rule violations | 1h | P2-T1 | ✅ DONE |
| P2-T3 | Repository Interfaces | Define interfaces for all repositories | 1h | P2-T1 | ✅ DONE |
| P2-T4 | Account Repository | PostgreSQL implementation for accounts | 2h | P2-T3, P1-T6 | ✅ DONE |
| P2-T5 | Balance Repository | PostgreSQL implementation with locking | 3h | P2-T3, P1-T6 | ✅ DONE |
| P2-T6 | Transaction Repository | PostgreSQL implementation with idempotency | 2h | P2-T3, P1-T6 | ✅ DONE |
| P2-T7 | Ledger Repository | PostgreSQL implementation (append-only) | 1.5h | P2-T3, P1-T6 | ✅ DONE |
| P2-T8 | Transaction Service | Business logic for top-up, bonus, spend | 4h | P2-T4 to P2-T7 | ✅ DONE |

### P2 Task Details

#### P2-T1: Domain Models ✅
- [x] Create `internal/domain/asset_type.go`
- [x] Create `internal/domain/account.go`
- [x] Create `internal/domain/balance.go`
- [x] Create `internal/domain/transaction.go`
- [x] Create `internal/domain/ledger_entry.go`
- [x] Add validation tags to all structs
- [x] Use shopspring/decimal for monetary values

#### P2-T2: Domain Errors ✅
- [x] Create `internal/domain/errors.go`
- [x] Define error types:
  - `ErrInsufficientFunds`
  - `ErrAccountNotFound`
  - `ErrAssetTypeNotFound`
  - `ErrDuplicateIdempotencyKey`
  - `ErrTransactionInProgress`
  - `ErrInvalidAmount`
  - `ErrConcurrencyConflict`

#### P2-T3: Repository Interfaces ✅
- [x] Create `internal/repository/interfaces.go`
- [x] Define `AccountRepository` interface
- [x] Define `BalanceRepository` interface
- [x] Define `TransactionRepository` interface
- [x] Define `LedgerRepository` interface
- [x] Define `AssetTypeRepository` interface

#### P2-T4: Account Repository ✅
- [x] Create `internal/repository/account_repo.go`
- [x] Implement `Create` (idempotent by external_id)
- [x] Implement `GetByID`
- [x] Implement `GetByExternalID`
- [x] Implement `List` with pagination

#### P2-T5: Balance Repository ✅
- [x] Create `internal/repository/balance_repo.go`
- [x] Implement `GetByAccountAndAsset`
- [x] Implement `GetAllByAccount`
- [x] Implement `UpdateWithLock` (SELECT FOR UPDATE pattern)
- [x] Implement `InitializeBalance`
- [x] Implement consistent lock ordering

#### P2-T6: Transaction Repository ✅
- [x] Create `internal/repository/transaction_repo.go`
- [x] Implement `Create` with idempotency check
- [x] Implement `GetByID`
- [x] Implement `GetByIdempotencyKey`
- [x] Implement `UpdateStatus`
- [x] Implement `ListByAccount` with pagination

#### P2-T7: Ledger Repository ✅
- [x] Create `internal/repository/ledger_repo.go`
- [x] Implement `CreateEntries` (batch insert)
- [x] Implement `GetByTransaction`
- [x] Implement `GetByAccount` with pagination
- [x] Ensure append-only (no update/delete)

#### P2-T8: Transaction Service ✅
- [x] Create `internal/service/transaction_service.go`
- [x] Implement `TopUp` with:
  - Idempotency check
  - Lock Treasury and User accounts
  - Create double-entry ledger
  - Update balances atomically
- [x] Implement `Bonus` (similar to TopUp, from Revenue)
- [x] Implement `Spend` with:
  - Idempotency check
  - Lock User and Revenue accounts
  - Validate sufficient balance
  - Create double-entry ledger
  - Update balances atomically
- [x] Implement retry logic for concurrency conflicts

---

## Phase 3: API Layer

**Objective**: Implement REST API endpoints with proper validation and error handling.
**Estimated Duration**: 2 days
**Priority**: 🟡 HIGH

| Task ID | Task | Description | Effort | Dependencies | Status |
|---------|------|-------------|--------|--------------|--------|
| P3-T1 | HTTP Server Setup | Gin router setup, graceful shutdown | 1h | P1-T5, P1-T6 | ✅ DONE |
| P3-T2 | Idempotency Middleware | Extract and validate Idempotency-Key header | 2h | P3-T1 | ✅ DONE |
| P3-T3 | Request/Response DTOs | Define request and response structures | 1.5h | P2-T1 | ✅ DONE |
| P3-T4 | Account Handlers | Create account, get balances endpoints | 2h | P3-T1, P3-T3, P2-T4 | ✅ DONE |
| P3-T5 | Transaction Handlers | TopUp, Bonus, Spend, Get transaction endpoints | 3h | P3-T2, P3-T3, P2-T8 | ✅ DONE |
| P3-T6 | Error Handling Middleware | Consistent error responses, panic recovery | 1.5h | P3-T1 | ✅ DONE |

### P3 Task Details

#### P3-T1: HTTP Server Setup ✅
- [x] Create `cmd/server/main.go`
- [x] Initialize Gin router with default middleware
- [x] Configure graceful shutdown with signal handling
- [x] Set up route groups (`/api/v1`, `/health`)
- [x] Implement dependency injection pattern

#### P3-T2: Idempotency Middleware ✅
- [x] Create `internal/middleware/idempotency.go`
- [x] Extract `Idempotency-Key` header
- [x] Validate key format (non-empty, max length)
- [x] Check for existing transaction with same key
- [x] Return cached response for completed transactions
- [x] Return 409 for in-progress transactions

#### P3-T3: Request/Response DTOs ✅
- [x] Create `internal/handler/dto.go`
- [x] Define request structs:
  - `CreateAccountRequest`
  - `TopUpRequest`
  - `BonusRequest`
  - `SpendRequest`
- [x] Define response structs:
  - `AccountResponse`
  - `BalanceResponse`
  - `TransactionResponse`
  - `ErrorResponse`
- [x] Add validation tags

#### P3-T4: Account Handlers ✅
- [x] Create `internal/handler/account_handler.go`
- [x] Implement `POST /api/v1/accounts`
- [x] Implement `GET /api/v1/accounts/:id`
- [x] Implement `GET /api/v1/accounts/:id/balances`
- [x] Implement `GET /api/v1/accounts/:id/balances/:asset`

#### P3-T5: Transaction Handlers ✅
- [x] Create `internal/handler/transaction_handler.go`
- [x] Implement `POST /api/v1/transactions/topup`
- [x] Implement `POST /api/v1/transactions/bonus`
- [x] Implement `POST /api/v1/transactions/spend`
- [x] Implement `GET /api/v1/transactions/:id`
- [x] Implement `GET /api/v1/accounts/:id/transactions`

#### P3-T6: Error Handling Middleware ✅
- [x] Create `internal/middleware/error_handler.go`
- [x] Create `internal/middleware/recovery.go`
- [x] Map domain errors to HTTP status codes
- [x] Ensure consistent JSON error format
- [x] Log errors with request context

---

## Phase 4: Testing

**Objective**: Comprehensive test coverage for all critical paths.
**Estimated Duration**: 2 days
**Priority**: 🟡 HIGH

| Task ID | Task | Description | Effort | Dependencies | Status |
|---------|------|-------------|--------|--------------|--------|
| P4-T1 | Test Infrastructure | Testcontainers setup, test helpers | 2h | P2-T8 | ✅ DONE |
| P4-T2 | Repository Tests | Integration tests for all repositories | 3h | P4-T1 | ✅ DONE |
| P4-T3 | Service Tests | Unit tests for transaction service | 3h | P4-T1 | ✅ DONE |
| P4-T4 | API Tests | End-to-end API tests | 2h | P4-T1, P3-T5 | ✅ DONE |
| P4-T5 | Concurrency Tests | Race condition and deadlock tests | 2h | P4-T1 | ✅ DONE |

### P4 Task Details

#### P4-T1: Test Infrastructure
- [x] Add testcontainers-go dependency
- [x] Create `internal/testutil/container.go`
- [x] Implement PostgreSQL test container setup
- [x] Create test database with migrations
- [x] Create helper functions for test data

#### P4-T2: Repository Tests
- [x] Create `internal/repository/account_repo_test.go`
- [x] Create `internal/repository/balance_repo_test.go`
- [x] Create `internal/repository/transaction_repo_test.go`
- [x] Create `internal/repository/ledger_repo_test.go`
- [x] Create `internal/repository/asset_type_repo_test.go`
- [x] Test idempotent creation
- [x] Test constraint violations

#### P4-T3: Service Tests
- [x] Create `internal/service/transaction_service_test.go`
- [x] Create `internal/service/account_service_test.go`
- [x] Test successful top-up flow
- [x] Test successful bonus flow
- [x] Test successful spend flow
- [x] Test insufficient funds error
- [x] Test idempotency (duplicate requests)
- [x] Test double-entry balance verification

#### P4-T4: API Tests
- [x] Create `internal/handler/account_handler_test.go`
- [x] Create `internal/handler/transaction_handler_test.go`
- [x] Create `internal/handler/handler_test.go` (test infrastructure)
- [x] Test all endpoints with valid inputs
- [x] Test validation errors
- [x] Test idempotency headers
- [x] Test error response formats

#### P4-T5: Concurrency Tests
- [x] Create `internal/service/concurrency_test.go`
- [x] Test parallel top-ups to same account
- [x] Test parallel spends from same account
- [x] Test spend exceeding balance under concurrency
- [x] Verify no lost updates
- [x] Verify no deadlocks (with timeout)
- [x] Test idempotency under concurrency

---

## Phase 5: Production Readiness

**Objective**: Prepare the service for production deployment.
**Estimated Duration**: 1 day
**Priority**: 🟢 MEDIUM

| Task ID | Task | Description | Effort | Dependencies | Status |
|---------|------|-------------|--------|--------------|--------|
| P5-T1 | Health Endpoints | Liveness and readiness probes | 1h | P3-T1 | ✅ DONE |
| P5-T2 | Structured Logging | JSON logging with request IDs | 1.5h | P3-T1 | ✅ DONE |
| P5-T3 | Graceful Shutdown | Clean connection draining | 1h | P3-T1 | ✅ DONE |
| P5-T4 | Configuration Validation | Startup validation, secure defaults | 1h | P1-T5 | ✅ DONE |
| P5-T5 | Documentation | API documentation, README | 2h | P3-T5 | ✅ DONE |

### P5 Task Details

#### P5-T1: Health Endpoints
- [x] Implemented in `internal/handler/server.go`
- [x] Implement `GET /health` (liveness) - returns 200 OK with status
- [x] Implement `GET /ready` (readiness) - checks database connectivity
- [x] Check database connectivity in readiness probe
- [x] Return appropriate status codes (200 healthy, 503 unhealthy)

#### P5-T2: Structured Logging
- [x] Enhanced `internal/middleware/logger.go`
- [x] Configure JSON log format with LogEntry struct
- [x] Add request ID generation (RequestIDMiddleware)
- [x] Log request/response details (method, path, status, duration)
- [x] Mask sensitive data in logs (authorization, idempotency-key headers)
- [x] Request ID propagation through context

#### P5-T3: Graceful Shutdown
- [x] Handle SIGTERM and SIGINT signals in `cmd/server/main.go`
- [x] Stop accepting new connections on shutdown
- [x] Wait for in-flight requests to complete (30s timeout)
- [x] Close database connections properly (defer in main)
- [x] Set appropriate timeout (30 seconds default)
- [x] Structured logging for shutdown events

#### P5-T4: Configuration Validation
- [x] Validate all required environment variables in `internal/config/config.go`
- [x] Set secure default values (30s shutdown timeout, etc.)
- [x] Validate database connection strings (postgres:// scheme, host, dbname)
- [x] Fail fast on invalid configuration with clear error messages
- [x] Validate timeout values (must be positive)
- [x] Validate LOG_FORMAT (json or text)

#### P5-T5: Documentation
- [x] Updated `README.md` with:
  - Complete setup instructions
  - Comprehensive API documentation with request/response examples
  - Technology stack table
  - Architecture overview and transaction flow diagram
  - Concurrency strategy explanation with multi-layer defense
  - Transaction guarantees (ACID)
- [x] Added curl examples for all API endpoints
- [x] Documented all environment variables with defaults
- [x] Added Kubernetes deployment configuration examples

---

## Phase 6: Bonus Features

**Objective**: Add optional enhancements for production excellence.
**Estimated Duration**: 1+ days
**Priority**: 🔵 LOW

| Task ID | Task | Description | Effort | Dependencies | Status |
|---------|------|-------------|--------|--------------|--------|
| P6-T1 | Cloud Deployment | Deploy to Railway/Fly.io | 2h | P5-T5 | ✅ DONE |
| P6-T2 | Prometheus Metrics | Request latency, error rates | 2h | P3-T1 | ✅ DONE |
| P6-T3 | Rate Limiting | Per-account rate limiting | 2h | P3-T1 | ✅ DONE |
| P6-T4 | Load Testing | k6 load test scripts | 2h | P6-T1 | ✅ DONE |

### P6 Task Details

#### P6-T1: Cloud Deployment ✅
- [x] Create Railway/Fly.io configuration (`fly.toml`)
- [x] Set up PostgreSQL managed database (documented in `docs/DEPLOYMENT.md`)
- [x] Configure environment variables
- [x] Set up CI/CD pipeline (`.github/workflows/deploy.yml`, `.github/workflows/ci.yml`)
- [x] Verify deployment with smoke tests (documented)

#### P6-T2: Prometheus Metrics ✅
- [x] Add prometheus client library (`github.com/prometheus/client_golang`)
- [x] Instrument HTTP handlers (`internal/middleware/metrics.go`)
- [x] Track transaction counts by type (`wallet_transactions_total`)
- [x] Track request latency histograms (`wallet_http_request_duration_seconds`)
- [x] Expose `/metrics` endpoint

#### P6-T3: Rate Limiting ✅
- [x] Create `internal/middleware/ratelimit.go`
- [x] Implement token bucket algorithm
- [x] Configure per-client limits (100 req/min default)
- [x] Return 429 with Retry-After header

#### P6-T4: Load Testing ✅
- [x] Create `tests/load/scenarios.js` with ramp-up, sustained, spike scenarios
- [x] Define realistic load patterns with configurable VUs and duration
- [x] Create `tests/load/concurrent_test.js` for concurrent operations
- [x] Test concurrent top-ups and spends with balance consistency checks
- [x] Define throughput and latency thresholds (p95<500ms, p99<1s)

---

## Dependency Graph

```
Phase 1: Foundation
P1-T1 ────┬──────────────────────────────────────────────> P2-T1
          │
          ├──> P1-T2 ──┬──> P1-T3 ──> P1-T4
          │            │
          │            └──> P1-T6 ──────────────────────> P2-T4, P2-T5, P2-T6, P2-T7
          │
          └──> P1-T5 ──┬──> P1-T6
                       │
                       └──────────────────────────────────> P3-T1

Phase 2: Core Domain
P2-T1 ──> P2-T2
      ──> P2-T3 ──> P2-T4 ──┐
                   P2-T5 ──┼──> P2-T8 ──────────────────> P3-T5, P4-T1
                   P2-T6 ──┤
                   P2-T7 ──┘

Phase 3: API Layer
P3-T1 ──> P3-T2 ──> P3-T5
      ──> P3-T6
P3-T3 ──> P3-T4

Phase 4: Testing
P4-T1 ──> P4-T2
      ──> P4-T3
      ──> P4-T4
      ──> P4-T5

Phase 5: Production Readiness
P5-T1 ──┐
P5-T2 ──┼──> P5-T5
P5-T3 ──┤
P5-T4 ──┘

Phase 6: Bonus Features
P6-T1 ──> P6-T4
P6-T2
P6-T3
```

---

## Quick Reference

### Starting a Task
1. Update status from ⬜ TODO to 🔄 IN_PROGRESS
2. Update the Summary table counts
3. Update IMPLEMENTATION_PLAN.md Progress Tracker

### Completing a Task
1. Verify all checklist items are done
2. Update status to ✅ DONE
3. Update the Summary table counts
4. Update IMPLEMENTATION_PLAN.md Progress Tracker

### Task Commands

```bash
# View current progress
grep -E "✅|🔄" docs/TASK_BREAKDOWN.md

# Count completed tasks
grep -c "✅ DONE" docs/TASK_BREAKDOWN.md
```

---

*Document End - Last Updated: 2026-02-21*

