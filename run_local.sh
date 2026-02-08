#!/bin/bash
# Run wallet service locally.
# One-time: in phpMyAdmin run sql/schema.sql then sql/seed.sql on wallet_db.
cd "$(dirname "$0")"
[ -n "$MYSQL_DSN" ] || export MYSQL_DSN="root:root@tcp(127.0.0.1:3306)/wallet_db?parseTime=true"
exec go run ./cmd/server
