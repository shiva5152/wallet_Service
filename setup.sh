#!/bin/bash
# Setup database and seed data. Requires MySQL client and wallet_db created.
# Usage: ./setup.sh [mysql connection args]
# Example: ./setup.sh -h 127.0.0.1 -P 3306 -u root -p

set -e
MYSQL_OPTS="${*:--h 127.0.0.1 -P 3306 -u root -p}"

echo "Applying schema..."
mysql $MYSQL_OPTS < sql/schema.sql

echo "Seeding data..."
mysql $MYSQL_OPTS < sql/seed.sql

echo "Done. Database wallet_db is ready."
