-- Wallet Service Seed Data
-- This script populates the database with initial data for development and testing
-- Run after migrations: psql $DATABASE_URL -f scripts/seed.sql

-- ============================================================================
-- Asset Types
-- Define the types of credits available in the system
-- ============================================================================
INSERT INTO asset_types (id, code, name, description, is_active) VALUES
    ('a0000000-0000-0000-0000-000000000001', 'GOLD_COINS', 'Gold Coins', 'Primary in-game currency used for purchases', true),
    ('a0000000-0000-0000-0000-000000000002', 'DIAMONDS', 'Diamonds', 'Premium currency for exclusive items', true),
    ('a0000000-0000-0000-0000-000000000003', 'LOYALTY_POINTS', 'Loyalty Points', 'Reward points earned through activity', true)
ON CONFLICT (code) DO NOTHING;

-- ============================================================================
-- System Accounts
-- Treasury: Source for top-ups (where purchased credits come from)
-- Revenue: Destination for spends, source for bonuses
-- ============================================================================
INSERT INTO accounts (id, external_id, account_type, name) VALUES
    ('b0000000-0000-0000-0000-000000000001', 'SYSTEM_TREASURY', 'SYSTEM', 'Treasury Account'),
    ('b0000000-0000-0000-0000-000000000002', 'SYSTEM_REVENUE', 'SYSTEM', 'Revenue Account')
ON CONFLICT (external_id) DO NOTHING;

-- ============================================================================
-- Test User Accounts
-- Two test users for development and testing
-- ============================================================================
INSERT INTO accounts (id, external_id, account_type, name) VALUES
    ('c0000000-0000-0000-0000-000000000001', 'user_alice', 'USER', 'Alice Johnson'),
    ('c0000000-0000-0000-0000-000000000002', 'user_bob', 'USER', 'Bob Smith')
ON CONFLICT (external_id) DO NOTHING;

-- ============================================================================
-- System Account Balances
-- System accounts have large initial balances (conceptually unlimited)
-- We use a very large number to simulate unlimited supply
-- ============================================================================

-- Treasury balances (source for top-ups)
INSERT INTO balances (id, account_id, asset_type_id, available_balance) VALUES
    ('d0000000-0000-0000-0000-000000000001', 'b0000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000001', 999999999999.00000000),
    ('d0000000-0000-0000-0000-000000000002', 'b0000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000002', 999999999999.00000000),
    ('d0000000-0000-0000-0000-000000000003', 'b0000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000003', 999999999999.00000000)
ON CONFLICT (account_id, asset_type_id) DO NOTHING;

-- Revenue balances (destination for spends, source for bonuses)
INSERT INTO balances (id, account_id, asset_type_id, available_balance) VALUES
    ('d0000000-0000-0000-0000-000000000004', 'b0000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000001', 999999999999.00000000),
    ('d0000000-0000-0000-0000-000000000005', 'b0000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000002', 999999999999.00000000),
    ('d0000000-0000-0000-0000-000000000006', 'b0000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000003', 999999999999.00000000)
ON CONFLICT (account_id, asset_type_id) DO NOTHING;

-- ============================================================================
-- Test User Initial Balances
-- Alice and Bob start with some credits for testing
-- ============================================================================

-- Alice's balances
INSERT INTO balances (id, account_id, asset_type_id, available_balance) VALUES
    ('d0000000-0000-0000-0000-000000000007', 'c0000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000001', 1000.00000000),
    ('d0000000-0000-0000-0000-000000000008', 'c0000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000002', 50.00000000),
    ('d0000000-0000-0000-0000-000000000009', 'c0000000-0000-0000-0000-000000000001', 'a0000000-0000-0000-0000-000000000003', 500.00000000)
ON CONFLICT (account_id, asset_type_id) DO NOTHING;

-- Bob's balances
INSERT INTO balances (id, account_id, asset_type_id, available_balance) VALUES
    ('d0000000-0000-0000-0000-000000000010', 'c0000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000001', 500.00000000),
    ('d0000000-0000-0000-0000-000000000011', 'c0000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000002', 25.00000000),
    ('d0000000-0000-0000-0000-000000000012', 'c0000000-0000-0000-0000-000000000002', 'a0000000-0000-0000-0000-000000000003', 250.00000000)
ON CONFLICT (account_id, asset_type_id) DO NOTHING;

-- ============================================================================
-- Summary of Seeded Data
-- ============================================================================
-- Asset Types: 3 (GOLD_COINS, DIAMONDS, LOYALTY_POINTS)
-- System Accounts: 2 (TREASURY, REVENUE)
-- User Accounts: 2 (Alice, Bob)
-- Balances: 12 (3 per account x 4 accounts)
--
-- Test Account Summary:
-- Alice: 1000 Gold Coins, 50 Diamonds, 500 Loyalty Points
-- Bob: 500 Gold Coins, 25 Diamonds, 250 Loyalty Points
-- ============================================================================

-- Verify seeded data
DO $$
DECLARE
    asset_count INTEGER;
    account_count INTEGER;
    balance_count INTEGER;
BEGIN
    SELECT COUNT(*) INTO asset_count FROM asset_types;
    SELECT COUNT(*) INTO account_count FROM accounts;
    SELECT COUNT(*) INTO balance_count FROM balances;
    
    RAISE NOTICE 'Seed completed: % asset types, % accounts, % balances',
        asset_count, account_count, balance_count;
END $$;

