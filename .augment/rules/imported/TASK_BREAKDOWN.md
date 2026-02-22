---
type: "agent_requested"
description: "Example description"
---

# Task Breakdown

> **Project**: Dino Ventures Wallet Service  
> **Version**: 1.0.0  
> **Last Updated**: 2026-02-21

---

## Summary

| Phase | Tasks | Completed | Status |
|-------|-------|-----------|--------|
| Phase 1: Foundation | 6 | 0 | ⬜ TODO |
| Phase 2: Core Domain | 8 | 0 | ⬜ TODO |
| Phase 3: API Layer | 6 | 0 | ⬜ TODO |
| Phase 4: Testing | 5 | 0 | ⬜ TODO |
| Phase 5: Production Readiness | 5 | 0 | ⬜ TODO |
| Phase 6: Bonus Features | 4 | 0 | ⬜ TODO |
| **Total** | **34** | **0** | **0%** |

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
| P1-T1 | Initialize Go Project | Create go.mod, directory structure, .gitignore | 0.5h | None | ⬜ TODO |
| P1-T2 | Create Docker Configuration | Dockerfile, docker-compose.yml with PostgreSQL | 1h | P1-T1 | ⬜ TODO |
| P1-T3 | Create Database Migrations | Schema for all 5 tables with constraints and indexes | 2h | P1-T2 | ⬜ TODO |
| P1-T4 | Create Seed Script | Asset types, system accounts, test user accounts with balances | 1.5h | P1-T3 | ⬜ TODO |
| P1-T5 | Configuration Management | Viper setup, environment variables, config struct | 1h | P1-T1 | ⬜ TODO |
| P1-T6 | Database Connection Layer | Connection pool, health check, retry logic | 1.5h | P1-T2, P1-T5 | ⬜ TODO |

### P1 Task Details

#### P1-T1: Initialize Go Project
- [ ] Create `go.mod` with module name `github.com/dinoventures/wallet-service`
- [ ] Create directory structure (`cmd/`, `internal/`, `migrations/`, `scripts/`)
- [ ] Create `.gitignore` for Go projects
- [ ] Add initial `README.md`

#### P1-T2: Create Docker Configuration
- [ ] Create `Dockerfile` with multi-stage build
- [ ] Create `docker-compose.yml` with:
  - PostgreSQL 15 service with volume persistence
  - App service with environment variables
  - Health checks for both services
- [ ] Create `Makefile` with common commands

#### P1-T3: Create Database Migrations
- [ ] Install golang-migrate
- [ ] Create `000001_init_schema.up.sql`:
  - `asset_types` table
  - `accounts` table
  - `balances` table with CHECK constraint
  - `transactions` table with idempotency key
  - `ledger_entries` table
  - All indexes
- [ ] Create `000001_init_schema.down.sql`

#### P1-T4: Create Seed Script
- [ ] Create `scripts/seed.sql`:
  - Asset types: GOLD_COINS, DIAMONDS, LOYALTY_POINTS
  - System accounts: TREASURY, REVENUE
  - Test user accounts: user_alice, user_bob
  - Initial balances for test users

#### P1-T5: Configuration Management
- [ ] Create `internal/config/config.go`
- [ ] Define Config struct with all environment variables
- [ ] Add validation for required fields
- [ ] Support `.env` file for local development

#### P1-T6: Database Connection Layer
- [ ] Create `internal/database/database.go`
- [ ] Implement connection pool with sqlx
- [ ] Configure pool size and timeouts
- [ ] Implement Ping/health check function
- [ ] Add graceful shutdown support

---

## Phase 2: Core Domain

**Objective**: Implement business logic, domain models, and repository layer.  
**Estimated Duration**: 3 days  
**Priority**: 🔴 CRITICAL

| Task ID | Task | Description | Effort | Dependencies | Status |
|---------|------|-------------|--------|--------------|--------|
| P2-T1 | Domain Models | Account, Balance, Transaction, LedgerEntry structs | 1.5h | P1-T1 | ⬜ TODO |
| P2-T2 | Domain Errors | Custom error types for business rule violations | 1h | P2-T1 | ⬜ TODO |
| P2-T3 | Repository Interfaces | Define interfaces for all repositories | 1h | P2-T1 | ⬜ TODO |
| P2-T4 | Account Repository | PostgreSQL implementation for accounts | 2h | P2-T3, P1-T6 | ⬜ TODO |
| P2-T5 | Balance Repository | PostgreSQL implementation with locking | 3h | P2-T3, P1-T6 | ⬜ TODO |
| P2-T6 | Transaction Repository | PostgreSQL implementation with idempotency | 2h | P2-T3, P1-T6 | ⬜ TODO |
| P2-T7 | Ledger Repository | PostgreSQL implementation (append-only) | 1.5h | P2-T3, P1-T6 | ⬜ TODO |
| P2-T8 | Transaction Service | Business logic for top-up, bonus, spend | 4h | P2-T4 to P2-T7 | ⬜ TODO |

### P2 Task Details

#### P2-T1: Domain Models
- [ ] Create `internal/domain/asset_type.go`
- [ ] Create `internal/domain/account.go`
- [ ] Create `internal/domain/balance.go`
- [ ] Create `internal/domain/transaction.go`
- [ ] Create `internal/domain/ledger_entry.go`
- [ ] Add validation tags to all structs
- [ ] Use shopspring/decimal for monetary values

#### P2-T2: Domain Errors
- [ ] Create `internal/domain/errors.go`
- [ ] Define error types:
  - `ErrInsufficientFunds`
  - `ErrAccountNotFound`
  - `ErrAssetTypeNotFound`
  - `ErrDuplicateIdempotencyKey`
  - `ErrTransactionInProgress`
  - `ErrInvalidAmount`
  - `ErrConcurrencyConflict`

#### P2-T3: Repository Interfaces
- [ ] Create `internal/repository/interfaces.go`
- [ ] Define `AccountRepository` interface
- [ ] Define `BalanceRepository` interface
- [ ] Define `TransactionRepository` interface
- [ ] Define `LedgerRepository` interface
- [ ] Define `AssetTypeRepository` interface

#### P2-T4: Account Repository
- [ ] Create `internal/repository/account_repo.go`
- [ ] Implement `Create` (idempotent by external_id)
- [ ] Implement `GetByID`
- [ ] Implement `GetByExternalID`
- [ ] Implement `List` with pagination

#### P2-T5: Balance Repository
- [ ] Create `internal/repository/balance_repo.go`
- [ ] Implement `GetByAccountAndAsset`
- [ ] Implement `GetAllByAccount`
- [ ] Implement `UpdateWithLock` (SELECT FOR UPDATE pattern)
- [ ] Implement `InitializeBalance`
- [ ] Implement consistent lock ordering

#### P2-T6: Transaction Repository
- [ ] Create `internal/repository/transaction_repo.go`
- [ ] Implement `Create` with idempotency check
- [ ] Implement `GetByID`
- [ ] Implement `GetByIdempotencyKey`
- [ ] Implement `UpdateStatus`
- [ ] Implement `ListByAccount` with pagination

#### P2-T7: Ledger Repository
- [ ] Create `internal/repository/ledger_repo.go`
- [ ] Implement `CreateEntries` (batch insert)
- [ ] Implement `GetByTransaction`
- [ ] Implement `GetByAccount` with pagination
- [ ] Ensure append-only (no update/delete)

#### P2-T8: Transaction Service
- [ ] Create `internal/service/transaction_service.go`
- [ ] Implement `TopUp` with:
  - Idempotency check
  - Lock Treasury and User accounts
  - Create double-entry ledger
  - Update balances atomically
- [ ] Implement `Bonus` (similar to TopUp, from Revenue)
- [ ] Implement `Spend` with:
  - Idempotency check
  - Lock User and Revenue accounts
  - Validate sufficient balance
  - Create double-entry ledger
  - Update balances atomically
- [ ] Implement retry logic for concurrency conflicts

---

## Phase 3: API Layer

**Objective**: Implement REST API endpoints with proper validation and error handling.
**Estimated Duration**: 2 days
**Priority**: 🟡 HIGH

| Task ID | Task | Description | Effort | Dependencies | Status |
|---------|------|-------------|--------|--------------|--------|
| P3-T1 | HTTP Server Setup | Gin router setup, graceful shutdown | 1h | P1-T5, P1-T6 | ⬜ TODO |
| P3-T2 | Idempotency Middleware | Extract and validate Idempotency-Key header | 2h | P3-T1 | ⬜ TODO |
| P3-T3 | Request/Response DTOs | Define request and response structures | 1.5h | P2-T1 | ⬜ TODO |
| P3-T4 | Account Handlers | Create account, get balances endpoints | 2h | P3-T1, P3-T3, P2-T4 | ⬜ TODO |
| P3-T5 | Transaction Handlers | TopUp, Bonus, Spend, Get transaction endpoints | 3h | P3-T2, P3-T3, P2-T8 | ⬜ TODO |
| P3-T6 | Error Handling Middleware | Consistent error responses, panic recovery | 1.5h | P3-T1 | ⬜ TODO |

### P3 Task Details

#### P3-T1: HTTP Server Setup
- [ ] Create `cmd/server/main.go`
- [ ] Initialize Gin router with default middleware
- [ ] Configure graceful shutdown with signal handling
- [ ] Set up route groups (`/api/v1`, `/health`)
- [ ] Implement dependency injection pattern

#### P3-T2: Idempotency Middleware
- [ ] Create `internal/middleware/idempotency.go`
- [ ] Extract `Idempotency-Key` header
- [ ] Validate key format (non-empty, max length)
- [ ] Check for existing transaction with same key
- [ ] Return cached response for completed transactions
- [ ] Return 409 for in-progress transactions

#### P3-T3: Request/Response DTOs
- [ ] Create `internal/handler/dto.go`
- [ ] Define request structs:
  - `CreateAccountRequest`
  - `TopUpRequest`
  - `BonusRequest`
  - `SpendRequest`
- [ ] Define response structs:
  - `AccountResponse`
  - `BalanceResponse`
  - `TransactionResponse`
  - `ErrorResponse`
- [ ] Add validation tags

#### P3-T4: Account Handlers
- [ ] Create `internal/handler/account_handler.go`
- [ ] Implement `POST /api/v1/accounts`
- [ ] Implement `GET /api/v1/accounts/:id`
- [ ] Implement `GET /api/v1/accounts/:id/balances`
- [ ] Implement `GET /api/v1/accounts/:id/balances/:asset`

#### P3-T5: Transaction Handlers
- [ ] Create `internal/handler/transaction_handler.go`
- [ ] Implement `POST /api/v1/transactions/topup`
- [ ] Implement `POST /api/v1/transactions/bonus`
- [ ] Implement `POST /api/v1/transactions/spend`
- [ ] Implement `GET /api/v1/transactions/:id`
- [ ] Implement `GET /api/v1/accounts/:id/transactions`

#### P3-T6: Error Handling Middleware
- [ ] Create `internal/middleware/error_handler.go`
- [ ] Create `internal/middleware/recovery.go`
- [ ] Map domain errors to HTTP status codes
- [ ] Ensure consistent JSON error format
- [ ] Log errors with request context

---

## Phase 4: Testing

**Objective**: Comprehensive test coverage for all critical paths.
**Estimated Duration**: 2 days
**Priority**: 🟡 HIGH

| Task ID | Task | Description | Effort | Dependencies | Status |
|---------|------|-------------|--------|--------------|--------|
| P4-T1 | Test Infrastructure | Testcontainers setup, test helpers | 2h | P2-T8 | ⬜ TODO |
| P4-T2 | Repository Tests | Integration tests for all repositories | 3h | P4-T1 | ⬜ TODO |
| P4-T3 | Service Tests | Unit tests for transaction service | 3h | P4-T1 | ⬜ TODO |
| P4-T4 | API Tests | End-to-end API tests | 2h | P4-T1, P3-T5 | ⬜ TODO |
| P4-T5 | Concurrency Tests | Race condition and deadlock tests | 2h | P4-T1 | ⬜ TODO |

### P4 Task Details

#### P4-T1: Test Infrastructure
- [ ] Add testcontainers-go dependency
- [ ] Create `internal/testutil/container.go`
- [ ] Implement PostgreSQL test container setup
- [ ] Create test database with migrations
- [ ] Create helper functions for test data

#### P4-T2: Repository Tests
- [ ] Create `internal/repository/account_repo_test.go`
- [ ] Create `internal/repository/balance_repo_test.go`
- [ ] Create `internal/repository/transaction_repo_test.go`
- [ ] Create `internal/repository/ledger_repo_test.go`
- [ ] Test idempotent creation
- [ ] Test constraint violations

#### P4-T3: Service Tests
- [ ] Create `internal/service/transaction_service_test.go`
- [ ] Test successful top-up flow
- [ ] Test successful bonus flow
- [ ] Test successful spend flow
- [ ] Test insufficient funds error
- [ ] Test idempotency (duplicate requests)
- [ ] Test double-entry balance verification

#### P4-T4: API Tests
- [ ] Create `internal/handler/account_handler_test.go`
- [ ] Create `internal/handler/transaction_handler_test.go`
- [ ] Test all endpoints with valid inputs
- [ ] Test validation errors
- [ ] Test idempotency headers
- [ ] Test error response formats

#### P4-T5: Concurrency Tests
- [ ] Create `internal/service/concurrency_test.go`
- [ ] Test parallel top-ups to same account
- [ ] Test parallel spends from same account
- [ ] Test spend exceeding balance under concurrency
- [ ] Verify no lost updates
- [ ] Verify no deadlocks (with timeout)

---

## Phase 5: Production Readiness

**Objective**: Prepare the service for production deployment.
**Estimated Duration**: 1 day
**Priority**: 🟢 MEDIUM

| Task ID | Task | Description | Effort | Dependencies | Status |
|---------|------|-------------|--------|--------------|--------|
| P5-T1 | Health Endpoints | Liveness and readiness probes | 1h | P3-T1 | ⬜ TODO |
| P5-T2 | Structured Logging | JSON logging with request IDs | 1.5h | P3-T1 | ⬜ TODO |
| P5-T3 | Graceful Shutdown | Clean connection draining | 1h | P3-T1 | ⬜ TODO |
| P5-T4 | Configuration Validation | Startup validation, secure defaults | 1h | P1-T5 | ⬜ TODO |
| P5-T5 | Documentation | API documentation, README | 2h | P3-T5 | ⬜ TODO |

### P5 Task Details

#### P5-T1: Health Endpoints
- [ ] Create `internal/handler/health_handler.go`
- [ ] Implement `GET /health` (liveness)
- [ ] Implement `GET /ready` (readiness)
- [ ] Check database connectivity in readiness
- [ ] Return appropriate status codes

#### P5-T2: Structured Logging
- [ ] Create `internal/middleware/logging.go`
- [ ] Configure JSON log format
- [ ] Add request ID generation
- [ ] Log request/response details
- [ ] Mask sensitive data in logs

#### P5-T3: Graceful Shutdown
- [ ] Handle SIGTERM and SIGINT signals
- [ ] Stop accepting new connections
- [ ] Wait for in-flight requests to complete
- [ ] Close database connections properly
- [ ] Set appropriate timeout

#### P5-T4: Configuration Validation
- [ ] Validate all required environment variables
- [ ] Set secure default values
- [ ] Validate connection strings
- [ ] Fail fast on invalid configuration

#### P5-T5: Documentation
- [ ] Update `README.md` with:
  - Setup instructions
  - API documentation
  - Technology choices rationale
  - Concurrency strategy explanation
- [ ] Add API examples with curl

---

## Phase 6: Bonus Features

**Objective**: Add optional enhancements for production excellence.
**Estimated Duration**: 1+ days
**Priority**: 🔵 LOW

| Task ID | Task | Description | Effort | Dependencies | Status |
|---------|------|-------------|--------|--------------|--------|
| P6-T1 | Cloud Deployment | Deploy to Railway/Fly.io | 2h | P5-T5 | ⬜ TODO |
| P6-T2 | Prometheus Metrics | Request latency, error rates | 2h | P3-T1 | ⬜ TODO |
| P6-T3 | Rate Limiting | Per-account rate limiting | 2h | P3-T1 | ⬜ TODO |
| P6-T4 | Load Testing | k6 load test scripts | 2h | P6-T1 | ⬜ TODO |

### P6 Task Details

#### P6-T1: Cloud Deployment
- [ ] Create Railway/Fly.io configuration
- [ ] Set up PostgreSQL managed database
- [ ] Configure environment variables
- [ ] Set up CI/CD pipeline
- [ ] Verify deployment with smoke tests

#### P6-T2: Prometheus Metrics
- [ ] Add prometheus client library
- [ ] Instrument HTTP handlers
- [ ] Track transaction counts by type
- [ ] Track request latency histograms
- [ ] Expose `/metrics` endpoint

#### P6-T3: Rate Limiting
- [ ] Create `internal/middleware/ratelimit.go`
- [ ] Implement token bucket algorithm
- [ ] Configure per-account limits
- [ ] Return 429 with Retry-After header

#### P6-T4: Load Testing
- [ ] Create `tests/load/scenarios.js`
- [ ] Define realistic load patterns
- [ ] Test concurrent top-ups
- [ ] Test concurrent spends
- [ ] Measure throughput and latency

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

