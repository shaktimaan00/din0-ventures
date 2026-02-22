# Load Testing Guide

> **Project**: Dino Ventures Wallet Service  
> **Tool**: k6 by Grafana Labs  
> **Last Updated**: 2026-02-21

---

## Prerequisites

### Install k6

```bash
# macOS
brew install k6

# Linux (Debian/Ubuntu)
sudo gpg -k
sudo gpg --no-default-keyring --keyring /usr/share/keyrings/k6-archive-keyring.gpg \
  --keyserver hkp://keyserver.ubuntu.com:80 --recv-keys C5AD17C747E3415A3642D57D77C6C491D6AC1D69
echo "deb [signed-by=/usr/share/keyrings/k6-archive-keyring.gpg] https://dl.k6.io/deb stable main" | \
  sudo tee /etc/apt/sources.list.d/k6.list
sudo apt-get update && sudo apt-get install k6

# Docker
docker pull grafana/k6
```

---

## Test Scenarios

### 1. scenarios.js - Mixed Workload Tests

Contains three test scenarios:

| Scenario | Description | Duration |
|----------|-------------|----------|
| **rampUp** | Gradually increase VUs from 0 to 10 | ~2 min |
| **sustained** | Constant load with configurable VUs | 30s default |
| **spike** | Sudden traffic spike to 50 VUs | ~1 min |

**Run:**
```bash
# Local server
k6 run tests/load/scenarios.js

# Custom configuration
k6 run tests/load/scenarios.js -e BASE_URL=http://localhost:8080 -e VUS=20 -e DURATION=1m

# Against deployed service
k6 run tests/load/scenarios.js -e BASE_URL=https://dino-wallet-service.fly.dev
```

### 2. concurrent_test.js - Concurrency Stress Tests

Tests balance consistency under concurrent operations:

| Scenario | Description | VUs |
|----------|-------------|-----|
| **concurrentTopups** | 20 VUs doing 100 top-ups to same account | 20 |
| **concurrentSpends** | 20 VUs doing 100 spends from same account | 20 |
| **mixedConcurrent** | 30 VUs doing mixed ops on same account | 30 |

**Run:**
```bash
k6 run tests/load/concurrent_test.js
```

---

## Expected Results

### Performance Thresholds

| Metric | Threshold | Description |
|--------|-----------|-------------|
| `http_req_duration p(95)` | < 500ms | 95th percentile response time |
| `http_req_duration p(99)` | < 1000ms | 99th percentile response time |
| `http_req_failed` | < 1% | Error rate |
| `transaction_success` | > 99% | Transaction success rate |
| `topup_duration p(95)` | < 300ms | Top-up latency |
| `spend_duration p(95)` | < 300ms | Spend latency |

### Concurrency Thresholds

| Metric | Threshold | Description |
|--------|-----------|-------------|
| `concurrent_success` | > 95% | Success rate under concurrency |
| `balance_inconsistencies` | = 0 | No negative balances |
| `http_req_duration p(99)` | < 2000ms | Allowing for lock contention |

---

## Sample Output

```
          /\      |‾‾| /‾‾/   /‾‾/   
     /\  /  \     |  |/  /   /  /    
    /  \/    \    |     (   /   ‾‾\  
   /          \   |  |\  \ |  (‾)  | 
  / __________ \  |__| \__\ \_____/ .io

     execution: local
        script: tests/load/scenarios.js
        output: -

     scenarios: (100.00%) 3 scenarios, 60 max VUs, 6m10s max duration
              * rampUp: Up to 10 looping VUs for 2m0s
              * sustained: 10 looping VUs for 30s
              * spike: Up to 50 looping VUs for 1m5s

     ✓ topup status 201 or 200
     ✓ balance check status 200
     ✓ balance is positive
     ✓ spend status 201, 200, or 402

     checks.........................: 99.87% ✓ 12456  ✗ 16
     http_req_duration..............: avg=45.2ms p(95)=123ms p(99)=287ms
     http_req_failed................: 0.12%  ✓ 16     ✗ 12440
     topup_duration.................: avg=52.3ms p(95)=142ms
     spend_duration.................: avg=48.7ms p(95)=135ms
     transaction_success............: 99.87% ✓ 8304   ✗ 11
```

---

## Troubleshooting

### Rate Limiting (HTTP 429)

If you see many 429 responses, adjust rate limits:
```bash
# Disable rate limiting for load tests
RATE_LIMIT_ENABLED=false ./wallet-service
```

### Connection Errors

Increase database connection pool:
```bash
DB_MAX_OPEN_CONNS=50 ./wallet-service
```

### Lock Timeouts

If you see lock timeout errors, this indicates high contention on the same accounts. Consider:
- Using more test accounts
- Reducing concurrent VUs
- Increasing `DB_LOCK_TIMEOUT`

