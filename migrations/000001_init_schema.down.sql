-- Wallet Service Initial Schema - Rollback
-- Drops all tables in reverse dependency order

-- Drop ledger_entries first (depends on transactions, accounts, asset_types)
DROP TABLE IF EXISTS ledger_entries;

-- Drop transactions (depends on accounts, asset_types)
DROP TABLE IF EXISTS transactions;

-- Drop balances (depends on accounts, asset_types)
DROP TABLE IF EXISTS balances;

-- Drop accounts (no dependencies on other app tables)
DROP TABLE IF EXISTS accounts;

-- Drop asset_types (no dependencies)
DROP TABLE IF EXISTS asset_types;

-- Note: We don't drop the uuid-ossp extension as it may be used by other schemas

