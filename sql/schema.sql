-- Wallet Service Schema (double-entry ledger)
-- Run this before seed.sql

CREATE DATABASE IF NOT EXISTS wallet_db;
USE wallet_db;

-- Virtual asset types (e.g. Gold Coins, Loyalty Points)
CREATE TABLE IF NOT EXISTS asset_types (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    code VARCHAR(50) NOT NULL UNIQUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB;

-- Accounts: one per (user + asset_type). System accounts use user_id = 0.
-- Balance is denormalized for reads; ledger is source of truth.
CREATE TABLE IF NOT EXISTS accounts (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT NOT NULL COMMENT '0 = system (Treasury)',
    asset_type_id BIGINT NOT NULL,
    type ENUM('user', 'system') NOT NULL,
    balance BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uq_user_asset (user_id, asset_type_id),
    FOREIGN KEY (asset_type_id) REFERENCES asset_types(id)
) ENGINE=InnoDB;

-- Business transaction (idempotency_key unique for idempotent requests)
CREATE TABLE IF NOT EXISTS transactions (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    idempotency_key VARCHAR(64) NOT NULL UNIQUE,
    type ENUM('topup', 'bonus', 'spend') NOT NULL,
    amount BIGINT NOT NULL,
    from_account_id BIGINT NULL,
    to_account_id BIGINT NULL,
    reference VARCHAR(255) DEFAULT '',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (from_account_id) REFERENCES accounts(id),
    FOREIGN KEY (to_account_id) REFERENCES accounts(id)
) ENGINE=InnoDB;

-- Double-entry ledger: every transaction creates two entries (debit + credit)
CREATE TABLE IF NOT EXISTS ledger_entries (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    transaction_id BIGINT NOT NULL,
    account_id BIGINT NOT NULL,
    amount BIGINT NOT NULL,
    direction ENUM('debit', 'credit') NOT NULL,
    balance_after BIGINT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (transaction_id) REFERENCES transactions(id),
    FOREIGN KEY (account_id) REFERENCES accounts(id),
    INDEX idx_ledger_account (account_id),
    INDEX idx_ledger_tx (transaction_id)
) ENGINE=InnoDB;
