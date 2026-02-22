# API Testing Guide

> **Dino Ventures Wallet Service**  
> **Tested**: 2026-02-22  
> **Environment**: Local (http://localhost:8080)

This guide provides comprehensive, copy-paste-ready curl commands to test all API endpoints with real example responses.

---

## Table of Contents

1. [Prerequisites](#prerequisites)
2. [Health & Readiness](#health--readiness)
3. [Asset Types](#asset-types)
4. [Account Management](#account-management)
5. [Transactions](#transactions)
6. [Error Cases](#error-cases)
7. [Prometheus Metrics](#prometheus-metrics)
8. [Test Results Summary](#test-results-summary)

---

## Prerequisites

Start the local environment before testing:

```bash
# 1. Start PostgreSQL database
make docker-up

# 2. Apply database migrations
make migrate-up

# 3. Seed initial data (3 asset types, 4 accounts, 12 balances)
make seed

# 4. Start the wallet service
make run
```

**Seeded Test Data:**

| Account | External ID | Type | Initial Balances |
|---------|-------------|------|------------------|
| Alice | user_alice | USER | 1000 Gold, 50 Diamonds, 500 Loyalty |
| Bob | user_bob | USER | 500 Gold, 25 Diamonds, 250 Loyalty |
| Treasury | SYSTEM_TREASURY | SYSTEM | 999,999,999,999 each |
| Revenue | SYSTEM_REVENUE | SYSTEM | 999,999,999,999 each |

**Account UUIDs:**
- Alice: `c0000000-0000-0000-0000-000000000001`
- Bob: `c0000000-0000-0000-0000-000000000002`
- Treasury: `b0000000-0000-0000-0000-000000000001`
- Revenue: `b0000000-0000-0000-0000-000000000002`

---

## Health & Readiness

### GET /health (Liveness Probe)

Returns 200 if the service is running.

```bash
curl -s http://localhost:8080/health
```

**Response (200 OK):**
```json
{
  "status": "healthy",
  "timestamp": "2026-02-22T11:23:27Z"
}
```

### GET /ready (Readiness Probe)

Returns 200 if the service can accept requests (database connected).

```bash
curl -s http://localhost:8080/ready
```

**Response (200 OK):**
```json
{
  "status": "ready"
}
```

---

## Asset Types

### GET /api/v1/asset-types

List all available asset types.

```bash
curl -s http://localhost:8080/api/v1/asset-types
```

**Response (200 OK):**
```json
{
  "asset_types": [
    {
      "id": "a0000000-0000-0000-0000-000000000002",
      "code": "DIAMONDS",
      "name": "Diamonds",
      "description": "Premium currency for exclusive items"
    },
    {
      "id": "a0000000-0000-0000-0000-000000000001",
      "code": "GOLD_COINS",
      "name": "Gold Coins",
      "description": "Primary in-game currency used for purchases"
    },
    {
      "id": "a0000000-0000-0000-0000-000000000003",
      "code": "LOYALTY_POINTS",
      "name": "Loyalty Points",
      "description": "Reward points earned through activity"
    }
  ]
}
```

---

## Account Management

### POST /api/v1/accounts

Create a new user account.

```bash
curl -s -X POST http://localhost:8080/api/v1/accounts \
  -H "Content-Type: application/json" \
  -d '{
    "external_id": "test_user_charlie",
    "name": "Charlie Brown",
    "account_type": "USER"
  }'
```

**Response (201 Created):**
```json
{
  "id": "216e9fe1-bbb3-427e-aa74-b1f7bf7becec",
  "external_id": "test_user_charlie",
  "name": "Charlie Brown",
  "account_type": "USER",
  "created_at": "2026-02-22T11:23:48.200619Z",
  "updated_at": "0001-01-01T00:00:00Z"
}
```

### GET /api/v1/accounts/:id

Get account by UUID.

```bash
curl -s http://localhost:8080/api/v1/accounts/216e9fe1-bbb3-427e-aa74-b1f7bf7becec
```

**Response (200 OK):**
```json
{
  "id": "216e9fe1-bbb3-427e-aa74-b1f7bf7becec",
  "external_id": "test_user_charlie",
  "name": "Charlie Brown",
  "account_type": "USER",
  "created_at": "2026-02-22T11:23:48.200619Z",
  "updated_at": "0001-01-01T00:00:00Z"
}
```

### GET /api/v1/accounts/:id/balances

Get all balances for an account.

```bash
curl -s http://localhost:8080/api/v1/accounts/c0000000-0000-0000-0000-000000000001/balances
```

**Response (200 OK):**
```json
{
  "account_id": "c0000000-0000-0000-0000-000000000001",
  "balances": [
    {
      "asset_type": "DIAMONDS",
      "asset_name": "Diamonds",
      "available_balance": "50",
      "updated_at": "2026-02-22T11:22:41.007303Z"
    },
    {
      "asset_type": "GOLD_COINS",
      "asset_name": "Gold Coins",
      "available_balance": "1000",
      "updated_at": "2026-02-22T11:22:41.007303Z"
    },
    {
      "asset_type": "LOYALTY_POINTS",
      "asset_name": "Loyalty Points",
      "available_balance": "500",
      "updated_at": "2026-02-22T11:22:41.007303Z"
    }
  ]
}
```

### GET /api/v1/accounts/:id/balances/:asset

Get specific asset balance for an account.

```bash
curl -s http://localhost:8080/api/v1/accounts/c0000000-0000-0000-0000-000000000001/balances/GOLD_COINS
```

**Response (200 OK):**
```json
{
  "asset_type": "GOLD_COINS",
  "asset_name": "Gold Coins",
  "available_balance": "1000",
  "updated_at": "2026-02-22T11:22:41.007303Z"
}
```

---

## Transactions

All transaction endpoints require the `Idempotency-Key` header for safe retry handling.

### POST /api/v1/transactions/topup

Credit top-up: Transfer from Treasury to User account.

```bash
curl -s -X POST http://localhost:8080/api/v1/transactions/topup \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: test-topup-local-001" \
  -d '{
    "account_id": "c0000000-0000-0000-0000-000000000001",
    "asset_type": "GOLD_COINS",
    "amount": "100",
    "reference": "test_purchase_001"
  }'
```

**Response (201 Created):**
```json
{
  "id": "edb9601a-d7b9-4256-a63c-5d1aea264b4c",
  "idempotency_key": "test-topup-local-001",
  "transaction_type": "TOP_UP",
  "status": "COMPLETED",
  "source_account_id": "b0000000-0000-0000-0000-000000000001",
  "destination_account_id": "c0000000-0000-0000-0000-000000000001",
  "amount": "100",
  "reference": "test_purchase_001",
  "new_balance": "1100",
  "created_at": "2026-02-22T11:24:29.323138Z",
  "completed_at": "2026-02-22T16:54:29.378186+05:30"
}
```

### POST /api/v1/transactions/bonus

Issue bonus: Transfer from Revenue to User account.

```bash
curl -s -X POST http://localhost:8080/api/v1/transactions/bonus \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: test-bonus-local-001" \
  -d '{
    "account_id": "c0000000-0000-0000-0000-000000000001",
    "asset_type": "LOYALTY_POINTS",
    "amount": "50",
    "reference": "welcome_bonus"
  }'
```

**Response (201 Created):**
```json
{
  "id": "27fa8533-e764-4b7e-a961-baf73f3089ac",
  "idempotency_key": "test-bonus-local-001",
  "transaction_type": "BONUS",
  "status": "COMPLETED",
  "source_account_id": "b0000000-0000-0000-0000-000000000002",
  "destination_account_id": "c0000000-0000-0000-0000-000000000001",
  "amount": "50",
  "reference": "welcome_bonus",
  "new_balance": "550",
  "created_at": "2026-02-22T11:24:39.041518Z",
  "completed_at": "2026-02-22T16:54:39.058841+05:30"
}
```

### POST /api/v1/transactions/spend

Spend credits: Transfer from User to Revenue account.

```bash
curl -s -X POST http://localhost:8080/api/v1/transactions/spend \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: test-spend-local-002" \
  -d '{
    "account_id": "c0000000-0000-0000-0000-000000000001",
    "asset_type": "GOLD_COINS",
    "amount": "25",
    "reference": "game_purchase_002"
  }'
```

**Response (201 Created):**
```json
{
  "id": "32477f76-a908-4be0-98e3-8401ca573e6e",
  "idempotency_key": "test-spend-local-002",
  "transaction_type": "SPEND",
  "status": "COMPLETED",
  "source_account_id": "c0000000-0000-0000-0000-000000000001",
  "destination_account_id": "b0000000-0000-0000-0000-000000000002",
  "amount": "25",
  "reference": "game_purchase_002",
  "new_balance": "1075",
  "created_at": "2026-02-22T11:25:29.318863Z",
  "completed_at": "2026-02-22T16:55:29.333953+05:30"
}
```

### Idempotency Test

Reusing the same Idempotency-Key returns the original transaction (no duplicate processing).

```bash
curl -s -X POST http://localhost:8080/api/v1/transactions/topup \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: test-topup-local-001" \
  -d '{
    "account_id": "c0000000-0000-0000-0000-000000000001",
    "asset_type": "GOLD_COINS",
    "amount": "100",
    "reference": "test_purchase_001"
  }'
```

**Response (201 Created - Returns original transaction):**
```json
{
  "id": "edb9601a-d7b9-4256-a63c-5d1aea264b4c",
  "idempotency_key": "test-topup-local-001",
  "transaction_type": "TOP_UP",
  "status": "COMPLETED",
  "source_account_id": "b0000000-0000-0000-0000-000000000001",
  "destination_account_id": "c0000000-0000-0000-0000-000000000001",
  "amount": "100",
  "reference": "test_purchase_001",
  "new_balance": "1075",
  "created_at": "2026-02-22T11:24:29.323138Z",
  "completed_at": "2026-02-22T11:24:29.323138Z"
}
```

> **Note:** The `new_balance` reflects the current balance at query time, not the original transaction time.

### GET /api/v1/transactions/:id

Get transaction by ID.

```bash
curl -s http://localhost:8080/api/v1/transactions/edb9601a-d7b9-4256-a63c-5d1aea264b4c
```

**Response (200 OK):**
```json
{
  "id": "edb9601a-d7b9-4256-a63c-5d1aea264b4c",
  "idempotency_key": "test-topup-local-001",
  "transaction_type": "TOP_UP",
  "status": "COMPLETED",
  "source_account_id": "b0000000-0000-0000-0000-000000000001",
  "destination_account_id": "c0000000-0000-0000-0000-000000000001",
  "amount": "100",
  "reference": "test_purchase_001",
  "new_balance": "0",
  "created_at": "2026-02-22T11:24:29.323138Z",
  "completed_at": "2026-02-22T11:24:29.323138Z"
}
```

### GET /api/v1/accounts/:id/transactions

List all transactions for an account.

```bash
curl -s "http://localhost:8080/api/v1/accounts/c0000000-0000-0000-0000-000000000001/transactions?limit=10"
```

**Response (200 OK):**
```json
{
  "transactions": [
    {
      "id": "32477f76-a908-4be0-98e3-8401ca573e6e",
      "idempotency_key": "test-spend-local-002",
      "transaction_type": "SPEND",
      "status": "COMPLETED",
      "source_account_id": "c0000000-0000-0000-0000-000000000001",
      "destination_account_id": "b0000000-0000-0000-0000-000000000002",
      "amount": "25",
      "reference": "game_purchase_002",
      "created_at": "2026-02-22T11:25:29.318863Z"
    },
    {
      "id": "27fa8533-e764-4b7e-a961-baf73f3089ac",
      "idempotency_key": "test-bonus-local-001",
      "transaction_type": "BONUS",
      "status": "COMPLETED",
      "source_account_id": "b0000000-0000-0000-0000-000000000002",
      "destination_account_id": "c0000000-0000-0000-0000-000000000001",
      "amount": "50",
      "reference": "welcome_bonus",
      "created_at": "2026-02-22T11:24:39.041518Z"
    },
    {
      "id": "edb9601a-d7b9-4256-a63c-5d1aea264b4c",
      "idempotency_key": "test-topup-local-001",
      "transaction_type": "TOP_UP",
      "status": "COMPLETED",
      "source_account_id": "b0000000-0000-0000-0000-000000000001",
      "destination_account_id": "c0000000-0000-0000-0000-000000000001",
      "amount": "100",
      "reference": "test_purchase_001",
      "created_at": "2026-02-22T11:24:29.323138Z"
    }
  ],
  "limit": 10,
  "offset": 0
}
```

---

## Error Cases

### Missing Idempotency-Key Header

```bash
curl -s -X POST http://localhost:8080/api/v1/transactions/topup \
  -H "Content-Type: application/json" \
  -d '{
    "account_id": "c0000000-0000-0000-0000-000000000001",
    "asset_type": "GOLD_COINS",
    "amount": "100"
  }'
```

**Response (400 Bad Request):**
```json
{
  "code": "MISSING_IDEMPOTENCY_KEY",
  "message": "Idempotency-Key header is required for this operation"
}
```

### Invalid Amount (Zero)

```bash
curl -s -X POST http://localhost:8080/api/v1/transactions/topup \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: test-invalid-001" \
  -d '{
    "account_id": "c0000000-0000-0000-0000-000000000001",
    "asset_type": "GOLD_COINS",
    "amount": "0"
  }'
```

**Response (400 Bad Request):**
```json
{
  "code": "INVALID_AMOUNT",
  "message": "Amount must be a positive value"
}
```

### Invalid Amount (Negative)

```bash
curl -s -X POST http://localhost:8080/api/v1/transactions/topup \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: test-invalid-002" \
  -d '{
    "account_id": "c0000000-0000-0000-0000-000000000001",
    "asset_type": "GOLD_COINS",
    "amount": "-50"
  }'
```

**Response (400 Bad Request):**
```json
{
  "code": "INVALID_AMOUNT",
  "message": "Amount must be a positive value"
}
```

### Insufficient Funds

```bash
curl -s -X POST http://localhost:8080/api/v1/transactions/spend \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: test-insufficient-001" \
  -d '{
    "account_id": "c0000000-0000-0000-0000-000000000001",
    "asset_type": "GOLD_COINS",
    "amount": "99999",
    "reference": "big_purchase"
  }'
```

**Response (402 Payment Required):**
```json
{
  "code": "INSUFFICIENT_FUNDS",
  "message": "Insufficient funds for this transaction"
}
```

### Non-Existent Account

```bash
curl -s http://localhost:8080/api/v1/accounts/00000000-0000-0000-0000-000000000999
```

**Response (404 Not Found):**
```json
{
  "code": "ACCOUNT_NOT_FOUND",
  "message": "The specified account was not found"
}
```

---

## Prometheus Metrics

### GET /metrics

Exposes Prometheus-format metrics for monitoring.

```bash
curl -s http://localhost:8080/metrics | head -20
```

**Response (200 OK - text/plain):**
```
# HELP go_gc_duration_seconds A summary of the wall-time pause duration in GC cycles.
# TYPE go_gc_duration_seconds summary
go_gc_duration_seconds{quantile="0"} 4.9667e-05
go_gc_duration_seconds{quantile="0.25"} 4.9667e-05
go_gc_duration_seconds{quantile="0.5"} 0.001504583
go_gc_duration_seconds_sum 0.00155425
go_gc_duration_seconds_count 2
# HELP go_goroutines Number of goroutines that currently exist.
# TYPE go_goroutines gauge
go_goroutines 11
# HELP go_info Information about the Go environment.
# TYPE go_info gauge
go_info{version="go1.24.0"} 1
```

---

## Test Results Summary

| # | Endpoint | Method | Description | Status | HTTP Code |
|---|----------|--------|-------------|--------|-----------|
| 1 | `/health` | GET | Liveness probe | ✅ PASS | 200 |
| 2 | `/ready` | GET | Readiness probe | ✅ PASS | 200 |
| 3 | `/api/v1/asset-types` | GET | List asset types | ✅ PASS | 200 |
| 4 | `/api/v1/accounts` | POST | Create account | ✅ PASS | 201 |
| 5 | `/api/v1/accounts/:id` | GET | Get account | ✅ PASS | 200 |
| 6 | `/api/v1/accounts/:id/balances` | GET | Get all balances | ✅ PASS | 200 |
| 7 | `/api/v1/accounts/:id/balances/:asset` | GET | Get specific balance | ✅ PASS | 200 |
| 8 | `/api/v1/transactions/topup` | POST | Credit top-up | ✅ PASS | 201 |
| 9 | `/api/v1/transactions/bonus` | POST | Issue bonus | ✅ PASS | 201 |
| 10 | `/api/v1/transactions/spend` | POST | Spend credits | ✅ PASS | 201 |
| 11 | `/api/v1/transactions/topup` | POST | Idempotency test | ✅ PASS | 201 |
| 12 | `/api/v1/transactions/:id` | GET | Get transaction | ✅ PASS | 200 |
| 13 | `/api/v1/accounts/:id/transactions` | GET | List transactions | ✅ PASS | 200 |
| 14 | `/api/v1/transactions/topup` | POST | Missing idempotency key | ✅ PASS | 400 |
| 15 | `/api/v1/transactions/topup` | POST | Invalid amount (zero) | ✅ PASS | 400 |
| 16 | `/api/v1/transactions/topup` | POST | Invalid amount (negative) | ✅ PASS | 400 |
| 17 | `/api/v1/transactions/spend` | POST | Insufficient funds | ✅ PASS | 402 |
| 18 | `/api/v1/accounts/:id` | GET | Non-existent account | ✅ PASS | 404 |
| 19 | `/metrics` | GET | Prometheus metrics | ✅ PASS | 200 |

**Total: 19/19 endpoints tested successfully (100%)**

---

## Balance Verification After Tests

After running all transactions, verify Alice's final balances:

```bash
curl -s http://localhost:8080/api/v1/accounts/c0000000-0000-0000-0000-000000000001/balances
```

**Expected Final Balances for Alice:**
- **GOLD_COINS**: 1000 + 100 (topup) - 25 (spend) = **1075**
- **LOYALTY_POINTS**: 500 + 50 (bonus) = **550**
- **DIAMONDS**: **50** (unchanged)

---

*Document generated: 2026-02-22*

