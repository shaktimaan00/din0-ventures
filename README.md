# Dino Ventures Wallet Service

A high-performance, production-ready wallet service for tracking user balances of application-specific credits (Gold Coins, Diamonds, Loyalty Points) in a gaming platform or loyalty rewards system.

## 🚀 Live Demo

**Production URL:** https://wallet-api-production-28f7.up.railway.app

| Endpoint | URL |
|----------|-----|
| Health Check | https://wallet-api-production-28f7.up.railway.app/health |
| Readiness | https://wallet-api-production-28f7.up.railway.app/ready |
| API Base | https://wallet-api-production-28f7.up.railway.app/api/v1 |

## Features

- **Multi-Asset Support**: Track multiple asset types (Gold Coins, Diamonds, Loyalty Points)
- **Transaction Types**: Top-up, Bonus, and Spend operations
- **Double-Entry Ledger**: Complete audit trail with balanced debits and credits
- **Concurrency Safe**: Pessimistic locking with deadlock prevention
- **Idempotent Operations**: Safe retry handling with idempotency keys
- **Data Integrity**: Database constraints ensure no negative balances
- **Production Ready**: Health checks, structured logging, graceful shutdown

## Tech Stack

| Component | Technology |
|-----------|------------|
| Language | Go 1.22+ |
| HTTP Framework | Gin |
| Database | PostgreSQL 15+ |
| ORM | sqlx |
| Decimal Handling | shopspring/decimal |
| UUID | google/uuid |
| Configuration | Viper |
| Containerization | Docker |

### Why This Stack?

**Go** was chosen for:
- Excellent concurrency primitives (goroutines, channels) for high-traffic scenarios
- Low memory footprint and fast startup times for containerized deployments
- Strong typing and compile-time safety for financial operations
- First-class database/sql support with connection pooling

**PostgreSQL** was chosen for:
- ACID compliance essential for financial transactions
- Row-level locking (`SELECT FOR UPDATE`) for concurrent access control
- CHECK constraints for database-enforced balance integrity
- SERIALIZABLE isolation level support for strict consistency

## Quick Start

### Prerequisites

- Go 1.22+
- Docker and Docker Compose
- Make

### Setup

```bash
# 1. Clone the repository
git clone https://github.com/shaktimaan00/din0-ventures.git
cd din0-ventures

# 2. Start the database
make docker-up

# 3. Run migrations
make migrate-up

# 4. Seed the database (creates test users and asset types)
make seed

# 5. Run the application
make run
```

The service will be available at `http://localhost:8080`.

---

## API Documentation

### Base URLs

All examples below can be tested against either environment:

| Environment | Base URL |
|-------------|----------|
| **🌐 Production** | `https://wallet-api-production-28f7.up.railway.app` |
| **💻 Local** | `http://localhost:8080` |

> **💡 Tip:** You can test the production API immediately without any local setup! Just use the production URL in the curl commands below.

### Authentication
All transaction endpoints require an `Idempotency-Key` header for safe retries.

### Endpoints

#### Health Checks

##### GET /health (Liveness Probe)
Returns 200 if the service is running.

**Production:**
```bash
curl -X GET https://wallet-api-production-28f7.up.railway.app/health
```

**Local:**
```bash
curl -X GET http://localhost:8080/health
```

Response:
```json
{"status": "healthy", "timestamp": "2026-02-21T10:30:00Z"}
```

##### GET /ready (Readiness Probe)
Returns 200 if the service can handle requests (database connected).

**Production:**
```bash
curl -X GET https://wallet-api-production-28f7.up.railway.app/ready
```

**Local:**
```bash
curl -X GET http://localhost:8080/ready
```

Response (healthy):
```json
{"status": "ready"}
```

Response (unhealthy - 503):
```json
{"status": "not ready", "error": "database connection failed"}
```

---

#### Account Management

##### POST /api/v1/accounts - Create Account

**Production:**
```bash
curl -X POST https://wallet-api-production-28f7.up.railway.app/api/v1/accounts \
  -H "Content-Type: application/json" \
  -d '{
    "external_id": "user_12345",
    "name": "John Doe",
    "account_type": "USER",
    "metadata": {"email": "john@example.com"}
  }'
```

**Local:**
```bash
curl -X POST http://localhost:8080/api/v1/accounts \
  -H "Content-Type: application/json" \
  -d '{
    "external_id": "user_12345",
    "name": "John Doe",
    "account_type": "USER",
    "metadata": {"email": "john@example.com"}
  }'
```

Response (201 Created):
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "external_id": "user_12345",
  "name": "John Doe",
  "account_type": "USER",
  "status": "ACTIVE",
  "metadata": {"email": "john@example.com"},
  "created_at": "2026-02-21T10:30:00Z"
}
```

##### GET /api/v1/accounts/:id - Get Account

> **Try it now!** Use Alice's pre-seeded account: `c0000000-0000-0000-0000-000000000001`

**Production:**
```bash
curl -X GET https://wallet-api-production-28f7.up.railway.app/api/v1/accounts/c0000000-0000-0000-0000-000000000001
```

**Local:**
```bash
curl -X GET http://localhost:8080/api/v1/accounts/c0000000-0000-0000-0000-000000000001
```

##### GET /api/v1/accounts/:id/balances - Get All Balances

**Production:**
```bash
curl -X GET https://wallet-api-production-28f7.up.railway.app/api/v1/accounts/c0000000-0000-0000-0000-000000000001/balances
```

**Local:**
```bash
curl -X GET http://localhost:8080/api/v1/accounts/c0000000-0000-0000-0000-000000000001/balances
```

Response:
```json
{
  "account_id": "c0000000-0000-0000-0000-000000000001",
  "balances": [
    {"asset_type": "GOLD_COINS", "available_balance": "1000.00"},
    {"asset_type": "DIAMONDS", "available_balance": "50.00"},
    {"asset_type": "LOYALTY_POINTS", "available_balance": "500.00"}
  ]
}
```

##### GET /api/v1/accounts/:id/balances/:asset - Get Specific Balance

**Production:**
```bash
curl -X GET https://wallet-api-production-28f7.up.railway.app/api/v1/accounts/c0000000-0000-0000-0000-000000000001/balances/GOLD_COINS
```

**Local:**
```bash
curl -X GET http://localhost:8080/api/v1/accounts/c0000000-0000-0000-0000-000000000001/balances/GOLD_COINS
```

Response:
```json
{
  "account_id": "c0000000-0000-0000-0000-000000000001",
  "asset_type": "GOLD_COINS",
  "available_balance": "1000.00"
}
```

---

#### Transactions

All transaction endpoints require the `Idempotency-Key` header.

> **Pre-seeded Test Accounts:**
> - Alice: `c0000000-0000-0000-0000-000000000001`
> - Bob: `c0000000-0000-0000-0000-000000000002`

##### POST /api/v1/transactions/topup - Credit Top-up
Transfers credits from Treasury to a user account.

**Production:**
```bash
curl -X POST https://wallet-api-production-28f7.up.railway.app/api/v1/transactions/topup \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: topup-$(date +%s)" \
  -d '{
    "account_id": "c0000000-0000-0000-0000-000000000001",
    "asset_type": "GOLD_COINS",
    "amount": "100.00",
    "reference": "purchase_order_123"
  }'
```

**Local:**
```bash
curl -X POST http://localhost:8080/api/v1/transactions/topup \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: topup-$(date +%s)" \
  -d '{
    "account_id": "c0000000-0000-0000-0000-000000000001",
    "asset_type": "GOLD_COINS",
    "amount": "100.00",
    "reference": "purchase_order_123"
  }'
```

Response (201 Created):
```json
{
  "id": "660e8400-e29b-41d4-a716-446655440001",
  "type": "TOP_UP",
  "status": "COMPLETED",
  "account_id": "c0000000-0000-0000-0000-000000000001",
  "asset_type": "GOLD_COINS",
  "amount": "100.00",
  "balance_after": "1100.00",
  "reference": "purchase_order_123",
  "created_at": "2026-02-21T10:31:00Z"
}
```

##### POST /api/v1/transactions/bonus - Issue Bonus
Transfers credits from Revenue account to a user account.

**Production:**
```bash
curl -X POST https://wallet-api-production-28f7.up.railway.app/api/v1/transactions/bonus \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: bonus-$(date +%s)" \
  -d '{
    "account_id": "c0000000-0000-0000-0000-000000000001",
    "asset_type": "LOYALTY_POINTS",
    "amount": "500.00",
    "reference": "welcome_bonus"
  }'
```

**Local:**
```bash
curl -X POST http://localhost:8080/api/v1/transactions/bonus \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: bonus-$(date +%s)" \
  -d '{
    "account_id": "c0000000-0000-0000-0000-000000000001",
    "asset_type": "LOYALTY_POINTS",
    "amount": "500.00",
    "reference": "welcome_bonus"
  }'
```

##### POST /api/v1/transactions/spend - Spend Credits
Transfers credits from user account to Revenue account.

**Production:**
```bash
curl -X POST https://wallet-api-production-28f7.up.railway.app/api/v1/transactions/spend \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: spend-$(date +%s)" \
  -d '{
    "account_id": "c0000000-0000-0000-0000-000000000001",
    "asset_type": "GOLD_COINS",
    "amount": "50.00",
    "reference": "game_purchase_456"
  }'
```

**Local:**
```bash
curl -X POST http://localhost:8080/api/v1/transactions/spend \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: spend-$(date +%s)" \
  -d '{
    "account_id": "c0000000-0000-0000-0000-000000000001",
    "asset_type": "GOLD_COINS",
    "amount": "50.00",
    "reference": "game_purchase_456"
  }'
```

Response (insufficient funds - 402):
```json
{
  "code": "INSUFFICIENT_FUNDS",
  "message": "insufficient funds: available 25.00, requested 50.00"
}
```

##### GET /api/v1/transactions/:id - Get Transaction

**Production:**
```bash
curl -X GET https://wallet-api-production-28f7.up.railway.app/api/v1/transactions/{transaction_id}
```

**Local:**
```bash
curl -X GET http://localhost:8080/api/v1/transactions/{transaction_id}
```

##### GET /api/v1/accounts/:id/transactions - List Account Transactions

**Production:**
```bash
curl -X GET "https://wallet-api-production-28f7.up.railway.app/api/v1/accounts/c0000000-0000-0000-0000-000000000001/transactions?limit=10&offset=0"
```

**Local:**
```bash
curl -X GET "http://localhost:8080/api/v1/accounts/c0000000-0000-0000-0000-000000000001/transactions?limit=10&offset=0"
```

---

#### Asset Types

##### GET /api/v1/asset-types - List Asset Types

**Production:**
```bash
curl -X GET https://wallet-api-production-28f7.up.railway.app/api/v1/asset-types
```

**Local:**
```bash
curl -X GET http://localhost:8080/api/v1/asset-types
```

Response:
```json
{
  "asset_types": [
    {"id": "...", "code": "GOLD_COINS", "name": "Gold Coins", "symbol": "🪙"},
    {"id": "...", "code": "DIAMONDS", "name": "Diamonds", "symbol": "💎"},
    {"id": "...", "code": "LOYALTY_POINTS", "name": "Loyalty Points", "symbol": "⭐"}
  ]
}
```

---

## Environment Variables

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `SERVER_PORT` | HTTP server port | `8080` | No |
| `SERVER_READ_TIMEOUT` | HTTP read timeout | `30s` | No |
| `SERVER_WRITE_TIMEOUT` | HTTP write timeout | `30s` | No |
| `SERVER_SHUTDOWN_TIMEOUT` | Graceful shutdown timeout | `30s` | No |
| `DATABASE_URL` | PostgreSQL connection string | `postgres://wallet:wallet@localhost:5432/wallet?sslmode=disable` | Yes |
| `DB_MAX_OPEN_CONNS` | Maximum open database connections | `25` | No |
| `DB_MAX_IDLE_CONNS` | Maximum idle database connections | `5` | No |
| `DB_CONN_MAX_LIFETIME` | Connection maximum lifetime | `5m` | No |
| `DB_CONN_MAX_IDLE_TIME` | Connection maximum idle time | `5m` | No |
| `DB_LOCK_TIMEOUT` | Database lock timeout | `5s` | No |
| `LOG_LEVEL` | Logging level (debug/info/warn/error) | `info` | No |
| `LOG_FORMAT` | Log format (json/text) | `json` | No |

---

## Architecture

### Project Structure

```
├── cmd/server/          # Application entry point
├── internal/
│   ├── config/          # Configuration management (Viper)
│   ├── database/        # Database connection pool
│   ├── domain/          # Domain models and errors
│   ├── handler/         # HTTP handlers (Gin)
│   ├── middleware/      # HTTP middleware
│   ├── repository/      # Data access layer
│   ├── service/         # Business logic
│   └── testutil/        # Test utilities
├── migrations/          # SQL migrations
├── scripts/             # Utility scripts (seed data)
├── docs/                # Documentation
├── docker-compose.yml
├── Dockerfile
└── Makefile
```

### Transaction Flow

```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│   Handler   │────▶│   Service   │────▶│ Repository  │
│  (HTTP/Gin) │     │  (Business) │     │   (Data)    │
└─────────────┘     └─────────────┘     └─────────────┘
                           │
                           ▼
                    ┌─────────────┐
                    │  PostgreSQL │
                    │  (Double-   │
                    │   Entry)    │
                    └─────────────┘
```

### Double-Entry Ledger

Every transaction creates two balanced ledger entries:

| Transaction Type | Source Account | Destination Account |
|-----------------|----------------|---------------------|
| TOP_UP | Treasury (DEBIT) | User (CREDIT) |
| BONUS | Revenue (DEBIT) | User (CREDIT) |
| SPEND | User (DEBIT) | Revenue (CREDIT) |

This ensures complete audit trail and balance reconciliation.

---

## Concurrency Strategy

The service implements a **multi-layer defense** against race conditions:

### 1. Pessimistic Locking (Primary)

```sql
SELECT * FROM balances
WHERE account_id = $1 AND asset_type_id = $2
FOR UPDATE
```

- Locks rows during transaction processing
- Prevents concurrent modifications

### 2. Deadlock Prevention

- Locks are always acquired in **ascending account ID order**
- Prevents circular wait conditions
- Lock timeout of 5 seconds (configurable)

### 3. Database Constraints (Last Defense)

```sql
CONSTRAINT balances_available_check CHECK (available_balance >= 0)
```

- Ensures balances never go negative
- Atomic enforcement at database level

### 4. Idempotency

- Unique constraint on `idempotency_key` in transactions table
- Safe to retry failed requests with same key
- Returns original response for duplicate requests

### Transaction Guarantees

| Guarantee | How It's Ensured |
|-----------|------------------|
| **Atomicity** | PostgreSQL transactions (BEGIN/COMMIT/ROLLBACK) |
| **Consistency** | Double-entry ledger, CHECK constraints |
| **Isolation** | SERIALIZABLE isolation level, row-level locks |
| **Durability** | PostgreSQL WAL, fsync |

---

## Development

```bash
# Run tests
make test

# Run tests with race detection
go test -race ./...

# Run linter
make lint

# Build binary
make build

# Generate test coverage
make test-coverage
```

## Production Deployment

### Kubernetes Probes

```yaml
livenessProbe:
  httpGet:
    path: /health
    port: 8080
  initialDelaySeconds: 5
  periodSeconds: 10

readinessProbe:
  httpGet:
    path: /ready
    port: 8080
  initialDelaySeconds: 5
  periodSeconds: 5
```

### Graceful Shutdown

The service handles SIGTERM and SIGINT signals:
1. Stops accepting new connections
2. Waits for in-flight requests (up to 30s timeout)
3. Closes database connections
4. Exits cleanly

---

## License

MIT License - See [LICENSE](LICENSE) for details.
