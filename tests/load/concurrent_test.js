// k6 Concurrent Operations Test for Dino Ventures Wallet Service
// Tests concurrent top-ups and spends to verify balance consistency
// Run with: k6 run tests/load/concurrent_test.js

import http from 'k6/http';
import { check, group } from 'k6';
import { Counter, Rate } from 'k6/metrics';
import { randomString, randomIntBetween } from 'https://jslib.k6.io/k6-utils/1.4.0/index.js';

// Custom metrics
const concurrentSuccess = new Rate('concurrent_success');
const concurrentErrors = new Counter('concurrent_errors');
const balanceInconsistencies = new Counter('balance_inconsistencies');

// Configuration
const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';
const API_BASE = `${BASE_URL}/api/v1`;

// Single test account for concurrent operations
const TEST_ACCOUNT = 'c0000000-0000-0000-0000-000000000001'; // Alice

export const options = {
  scenarios: {
    // Concurrent top-ups to same account
    concurrentTopups: {
      executor: 'shared-iterations',
      vus: 20,
      iterations: 100,
      maxDuration: '1m',
      exec: 'concurrentTopUp',
    },
    // Concurrent spends from same account
    concurrentSpends: {
      executor: 'shared-iterations',
      vus: 20,
      iterations: 100,
      maxDuration: '1m',
      exec: 'concurrentSpend',
      startTime: '1m30s',
    },
    // Mixed concurrent operations
    mixedConcurrent: {
      executor: 'shared-iterations',
      vus: 30,
      iterations: 150,
      maxDuration: '1m',
      exec: 'mixedConcurrentOps',
      startTime: '3m',
    },
  },
  thresholds: {
    concurrent_success: ['rate>0.95'],         // >95% success
    balance_inconsistencies: ['count==0'],     // No inconsistencies
    http_req_duration: ['p(99)<2000'],         // p99 < 2s (allowing for locks)
  },
};

// Helper: Generate unique idempotency key
function idempotencyKey() {
  return `k6-concurrent-${Date.now()}-${randomString(10)}`;
}

// Concurrent top-up test
export function concurrentTopUp() {
  const amount = randomIntBetween(1, 10);
  const headers = {
    'Content-Type': 'application/json',
    'Idempotency-Key': idempotencyKey(),
  };

  const res = http.post(
    `${API_BASE}/transactions/topup`,
    JSON.stringify({
      account_id: TEST_ACCOUNT,
      asset_type: 'GOLD_COINS',
      amount: amount.toString(),
      reference: `concurrent-topup-${randomString(6)}`,
    }),
    { headers }
  );

  const success = check(res, {
    'concurrent topup success': (r) => r.status === 201 || r.status === 200,
  });
  
  concurrentSuccess.add(success);
  if (!success && res.status !== 429) {
    concurrentErrors.add(1);
    console.log(`TopUp failed: ${res.status} - ${res.body}`);
  }
}

// Concurrent spend test
export function concurrentSpend() {
  const amount = randomIntBetween(1, 5);
  const headers = {
    'Content-Type': 'application/json',
    'Idempotency-Key': idempotencyKey(),
  };

  const res = http.post(
    `${API_BASE}/transactions/spend`,
    JSON.stringify({
      account_id: TEST_ACCOUNT,
      asset_type: 'GOLD_COINS',
      amount: amount.toString(),
      reference: `concurrent-spend-${randomString(6)}`,
    }),
    { headers }
  );

  // 402 (insufficient funds) is acceptable
  const success = check(res, {
    'concurrent spend success or insufficient funds': (r) =>
      r.status === 201 || r.status === 200 || r.status === 402,
  });

  concurrentSuccess.add(success);
  if (!success && res.status !== 429) {
    concurrentErrors.add(1);
    console.log(`Spend failed: ${res.status} - ${res.body}`);
  }
}

// Mixed concurrent operations
export function mixedConcurrentOps() {
  const operation = Math.random();
  
  if (operation < 0.4) {
    concurrentTopUp();
  } else if (operation < 0.8) {
    concurrentSpend();
  } else {
    // Balance check
    const res = http.get(`${API_BASE}/accounts/${TEST_ACCOUNT}/balances/GOLD_COINS`);
    check(res, {
      'balance check success': (r) => r.status === 200,
      'balance is non-negative': (r) => {
        if (r.status !== 200) return true;
        const body = JSON.parse(r.body);
        const balance = parseFloat(body.available_balance);
        if (balance < 0) {
          balanceInconsistencies.add(1);
          console.log(`INCONSISTENCY: Negative balance detected: ${balance}`);
          return false;
        }
        return true;
      },
    });
  }
}

