-- Seed data (runs after 01_schema in Docker init)
USE wallet_db;

INSERT INTO asset_types (name, code) VALUES
('Gold Coins', 'GOLD'),
('Diamonds', 'DIAMOND'),
('Loyalty Points', 'POINTS')
ON DUPLICATE KEY UPDATE name = VALUES(name);

-- Treasury pre-funded so all balances stay >= 0
INSERT INTO accounts (user_id, asset_type_id, type, balance) VALUES
(0, 1, 'system', 10000000),
(0, 2, 'system', 10000000),
(0, 3, 'system', 10000000)
ON DUPLICATE KEY UPDATE balance = VALUES(balance), updated_at = CURRENT_TIMESTAMP;

INSERT INTO accounts (user_id, asset_type_id, type, balance) VALUES
(1, 1, 'user', 1000),
(1, 2, 'user', 50),
(1, 3, 'user', 500),
(2, 1, 'user', 500),
(2, 2, 'user', 25),
(2, 3, 'user', 200)
ON DUPLICATE KEY UPDATE balance = VALUES(balance), updated_at = CURRENT_TIMESTAMP;
