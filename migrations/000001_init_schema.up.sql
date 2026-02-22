-- Wallet Service Initial Schema
-- This migration creates all core tables for the wallet service

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ============================================================================
-- Table: asset_types
-- Stores the types of assets/credits that can be tracked (Gold Coins, Diamonds, etc.)
-- ============================================================================
CREATE TABLE asset_types (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    code VARCHAR(50) NOT NULL,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT uk_asset_types_code UNIQUE (code)
);

COMMENT ON TABLE asset_types IS 'Defines the types of credits/assets that can be tracked in the wallet system';
COMMENT ON COLUMN asset_types.code IS 'Unique identifier code for the asset type (e.g., GOLD_COINS)';
COMMENT ON COLUMN asset_types.is_active IS 'Whether this asset type is currently active for transactions';

-- ============================================================================
-- Table: accounts
-- Stores user and system accounts that can hold balances
-- ============================================================================
CREATE TABLE accounts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    external_id VARCHAR(255) NOT NULL,
    account_type VARCHAR(20) NOT NULL,
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uk_accounts_external_id UNIQUE (external_id),
    CONSTRAINT chk_accounts_type CHECK (account_type IN ('USER', 'SYSTEM'))
);

CREATE INDEX idx_accounts_type ON accounts(account_type);
CREATE INDEX idx_accounts_created_at ON accounts(created_at DESC);

COMMENT ON TABLE accounts IS 'User and system accounts that can hold asset balances';
COMMENT ON COLUMN accounts.external_id IS 'External identifier for idempotent account creation';
COMMENT ON COLUMN accounts.account_type IS 'Type of account: USER for customers, SYSTEM for treasury/revenue';

-- ============================================================================
-- Table: balances
-- Stores current balance for each account-asset combination
-- Uses version column for optimistic locking
-- ============================================================================
CREATE TABLE balances (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    account_id UUID NOT NULL,
    asset_type_id UUID NOT NULL,
    available_balance DECIMAL(20,8) NOT NULL DEFAULT 0,
    version BIGINT NOT NULL DEFAULT 1,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT fk_balances_account FOREIGN KEY (account_id) 
        REFERENCES accounts(id) ON DELETE RESTRICT,
    CONSTRAINT fk_balances_asset_type FOREIGN KEY (asset_type_id) 
        REFERENCES asset_types(id) ON DELETE RESTRICT,
    CONSTRAINT uk_balances_account_asset UNIQUE (account_id, asset_type_id),
    CONSTRAINT chk_balances_non_negative CHECK (available_balance >= 0)
);

CREATE INDEX idx_balances_account_id ON balances(account_id);
CREATE INDEX idx_balances_asset_type_id ON balances(asset_type_id);

COMMENT ON TABLE balances IS 'Current balance for each account-asset combination';
COMMENT ON COLUMN balances.available_balance IS 'Current available balance (cannot be negative)';
COMMENT ON COLUMN balances.version IS 'Version number for optimistic locking';

-- ============================================================================
-- Table: transactions
-- Records all financial transactions with idempotency support
-- ============================================================================
CREATE TABLE transactions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    idempotency_key VARCHAR(255) NOT NULL,
    transaction_type VARCHAR(20) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'PENDING',
    source_account_id UUID NOT NULL,
    destination_account_id UUID NOT NULL,
    asset_type_id UUID NOT NULL,
    amount DECIMAL(20,8) NOT NULL,
    reference TEXT,
    metadata JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    
    CONSTRAINT uk_transactions_idempotency_key UNIQUE (idempotency_key),
    CONSTRAINT fk_transactions_source_account FOREIGN KEY (source_account_id) 
        REFERENCES accounts(id) ON DELETE RESTRICT,
    CONSTRAINT fk_transactions_dest_account FOREIGN KEY (destination_account_id) 
        REFERENCES accounts(id) ON DELETE RESTRICT,
    CONSTRAINT fk_transactions_asset_type FOREIGN KEY (asset_type_id) 
        REFERENCES asset_types(id) ON DELETE RESTRICT,
    CONSTRAINT chk_transactions_type CHECK (transaction_type IN ('TOP_UP', 'BONUS', 'SPEND')),
    CONSTRAINT chk_transactions_status CHECK (status IN ('PENDING', 'COMPLETED', 'FAILED')),
    CONSTRAINT chk_transactions_amount_positive CHECK (amount > 0),
    CONSTRAINT chk_transactions_different_accounts CHECK (source_account_id != destination_account_id)
);

CREATE INDEX idx_transactions_idempotency_key ON transactions(idempotency_key);
CREATE INDEX idx_transactions_source_account ON transactions(source_account_id);
CREATE INDEX idx_transactions_dest_account ON transactions(destination_account_id);
CREATE INDEX idx_transactions_created_at ON transactions(created_at DESC);
CREATE INDEX idx_transactions_type_status ON transactions(transaction_type, status);

COMMENT ON TABLE transactions IS 'Records all financial transactions with full audit trail';
COMMENT ON COLUMN transactions.idempotency_key IS 'Unique key to ensure idempotent processing';
COMMENT ON COLUMN transactions.transaction_type IS 'Type: TOP_UP (purchase), BONUS (reward), SPEND (use credits)';
COMMENT ON COLUMN transactions.status IS 'Transaction status: PENDING, COMPLETED, or FAILED';

-- ============================================================================
-- Table: ledger_entries
-- Double-entry ledger for complete audit trail (immutable)
-- ============================================================================
CREATE TABLE ledger_entries (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    transaction_id UUID NOT NULL,
    account_id UUID NOT NULL,
    asset_type_id UUID NOT NULL,
    entry_type VARCHAR(10) NOT NULL,
    amount DECIMAL(20,8) NOT NULL,
    balance_after DECIMAL(20,8) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT fk_ledger_entries_transaction FOREIGN KEY (transaction_id) 
        REFERENCES transactions(id) ON DELETE RESTRICT,
    CONSTRAINT fk_ledger_entries_account FOREIGN KEY (account_id) 
        REFERENCES accounts(id) ON DELETE RESTRICT,
    CONSTRAINT fk_ledger_entries_asset_type FOREIGN KEY (asset_type_id) 
        REFERENCES asset_types(id) ON DELETE RESTRICT,
    CONSTRAINT chk_ledger_entries_type CHECK (entry_type IN ('DEBIT', 'CREDIT')),
    CONSTRAINT chk_ledger_entries_amount_positive CHECK (amount > 0)
);

CREATE INDEX idx_ledger_entries_transaction ON ledger_entries(transaction_id);
CREATE INDEX idx_ledger_entries_account ON ledger_entries(account_id, created_at DESC);
CREATE INDEX idx_ledger_entries_asset_type ON ledger_entries(asset_type_id);

COMMENT ON TABLE ledger_entries IS 'Immutable double-entry ledger for audit trail';
COMMENT ON COLUMN ledger_entries.entry_type IS 'DEBIT decreases balance, CREDIT increases balance';
COMMENT ON COLUMN ledger_entries.balance_after IS 'Account balance after this entry was applied';

