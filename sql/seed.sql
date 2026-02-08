-- Seed data for Wallet Service
-- Run after schema.sql. Uses wallet_db.

USE wallet_db;

-- 1. Asset Types
INSERT INTO asset_types (name, code) VALUES
('Gold Coins', 'GOLD'),
('Diamonds', 'DIAMOND'),
('Loyalty Points', 'POINTS')
ON DUPLICATE KEY UPDATE name = VALUES(name);

-- 2. System accounts (Treasury): pre-funded pool so balances never go negative.
--    Top-up/bonus debit from here; spend credits back. All balances stay >= 0.
INSERT INTO accounts (user_id, asset_type_id, type, balance) VALUES
(0, 1, 'system', 10000000),
(0, 2, 'system', 10000000),
(0, 3, 'system', 10000000)
ON DUPLICATE KEY UPDATE balance = VALUES(balance), updated_at = CURRENT_TIMESTAMP;

-- 3. Users: assume user_id 1 and 2 exist; create their accounts with initial balances
-- User 1: 1000 Gold, 50 Diamonds, 500 Points
-- User 2: 500 Gold, 25 Diamonds, 200 Points
INSERT INTO accounts (user_id, asset_type_id, type, balance) VALUES
(1, 1, 'user', 1000),
(1, 2, 'user', 50),
(1, 3, 'user', 500),
(2, 1, 'user', 500),
(2, 2, 'user', 25),
(2, 3, 'user', 200)
ON DUPLICATE KEY UPDATE balance = VALUES(balance), updated_at = CURRENT_TIMESTAMP;
