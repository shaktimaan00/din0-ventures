// k6 Load Testing Scenarios for Dino Ventures Wallet Service
// Run with: k6 run tests/load/scenarios.js
// Environment variables:
//   - BASE_URL: API base URL (default: http://localhost:8080)
//   - VUS: Number of virtual users (default: 10)
//   - DURATION: Test duration (default: 30s)

import http from 'k6/http';
import { check, sleep, group } from 'k6';
import { Counter, Rate, Trend } from 'k6/metrics';
import { randomString, randomIntBetween } from 'https://jslib.k6.io/k6-utils/1.4.0/index.js';

// Custom metrics
const transactionSuccess = new Rate('transaction_success');
const transactionErrors = new Counter('transaction_errors');
const topupDuration = new Trend('topup_duration', true);
const spendDuration = new Trend('spend_duration', true);
const balanceCheckDuration = new Trend('balance_check_duration', true);

// Configuration
const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const API_BASE = `${BASE_URL}/api/v1`;

// Test accounts (created by seed.sql)
const TEST_ACCOUNTS = {
  alice: 'c0000000-0000-0000-0000-000000000001',
  bob: 'c0000000-0000-0000-0000-000000000002',
};

// Scenario configurations
export const options = {
  scenarios: {
    // Ramp-up test: Gradually increase load
    rampUp: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: [
        { duration: '30s', target: 10 },  // Ramp up to 10 VUs
        { duration: '1m', target: 10 },   // Stay at 10 VUs
        { duration: '30s', target: 0 },   // Ramp down
      ],
      gracefulRampDown: '10s',
      exec: 'mixedWorkload',
    },
    // Sustained load test
    sustained: {
      executor: 'constant-vus',
      vus: parseInt(__ENV.VUS) || 10,
      duration: __ENV.DURATION || '30s',
      exec: 'mixedWorkload',
      startTime: '2m30s', // Start after ramp-up
    },
    // Spike test: Sudden traffic spike
    spike: {
      executor: 'ramping-vus',
      startVUs: 0,
      stages: [
        { duration: '10s', target: 5 },   // Baseline
        { duration: '5s', target: 50 },   // Spike to 50 VUs
        { duration: '30s', target: 50 },  // Stay at spike
        { duration: '10s', target: 5 },   // Return to baseline
        { duration: '10s', target: 0 },   // Ramp down
      ],
      gracefulRampDown: '10s',
      exec: 'mixedWorkload',
      startTime: '4m', // Start after sustained
    },
  },
  thresholds: {
    http_req_duration: ['p(95)<500', 'p(99)<1000'],  // 95% < 500ms, 99% < 1s
    http_req_failed: ['rate<0.01'],                   // <1% error rate
    transaction_success: ['rate>0.99'],               // >99% success rate
    topup_duration: ['p(95)<300'],                    // Top-up p95 < 300ms
    spend_duration: ['p(95)<300'],                    // Spend p95 < 300ms
  },
};

// Helper: Generate unique idempotency key
function idempotencyKey() {
  return `k6-${Date.now()}-${randomString(8)}`;
}

// Helper: Make request with common headers
function apiRequest(method, path, body = null) {
  const headers = {
    'Content-Type': 'application/json',
    'Idempotency-Key': idempotencyKey(),
  };
  const url = `${API_BASE}${path}`;
  
  if (method === 'GET') {
    return http.get(url, { headers });
  } else if (method === 'POST') {
    return http.post(url, JSON.stringify(body), { headers });
  }
}

// Mixed workload scenario
export function mixedWorkload() {
  const accountId = Math.random() > 0.5 ? TEST_ACCOUNTS.alice : TEST_ACCOUNTS.bob;
  
  group('TopUp', () => {
    const amount = randomIntBetween(10, 100);
    const start = Date.now();
    const res = apiRequest('POST', '/transactions/topup', {
      account_id: accountId,
      asset_type: 'GOLD_COINS',
      amount: amount.toString(),
      reference: `k6-topup-${randomString(6)}`,
    });
    topupDuration.add(Date.now() - start);
    
    const success = check(res, {
      'topup status 201 or 200': (r) => r.status === 201 || r.status === 200,
    });
    transactionSuccess.add(success);
    if (!success) transactionErrors.add(1);
  });

  sleep(0.1); // Small pause between operations

  group('CheckBalance', () => {
    const start = Date.now();
    const res = http.get(`${API_BASE}/accounts/${accountId}/balances/GOLD_COINS`);
    balanceCheckDuration.add(Date.now() - start);
    
    check(res, {
      'balance check status 200': (r) => r.status === 200,
      'balance is positive': (r) => {
        const body = JSON.parse(r.body);
        return body.available_balance && parseFloat(body.available_balance) >= 0;
      },
    });
  });

  sleep(0.1);

  group('Spend', () => {
    const amount = randomIntBetween(1, 10);
    const start = Date.now();
    const res = apiRequest('POST', '/transactions/spend', {
      account_id: accountId,
      asset_type: 'GOLD_COINS',
      amount: amount.toString(),
      reference: `k6-spend-${randomString(6)}`,
    });
    spendDuration.add(Date.now() - start);
    
    // Spend might fail if insufficient funds - that's OK
    const success = check(res, {
      'spend status 201, 200, or 402': (r) => 
        r.status === 201 || r.status === 200 || r.status === 402,
    });
    if (res.status === 201 || res.status === 200) {
      transactionSuccess.add(true);
    } else if (res.status === 402) {
      // Insufficient funds is expected sometimes
      transactionSuccess.add(true);
    } else {
      transactionSuccess.add(false);
      transactionErrors.add(1);
    }
  });

  sleep(randomIntBetween(1, 3) / 10); // Variable think time
}

