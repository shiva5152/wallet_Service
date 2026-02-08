# Wallet Service

A closed-loop wallet service for virtual credits (e.g. Gold Coins, Loyalty Points). Built with **Go** and **MySQL**. Supports top-up (purchase), bonus (incentive), and spend flows with **double-entry ledger**, **idempotency**, and **deadlock-safe** concurrency.

## Features

- **Double-entry ledger**: Every transaction creates debit/credit ledger entries for full auditability.
- **Idempotency**: Requests with the same `Idempotency-Key` return the same result without double-applying.
- **Concurrency**: Row-level locking with **consistent lock ordering** (by account ID) to avoid deadlocks.
- **ACID**: All operations run in a single database transaction.

## Tech Stack

- **Go 1.24** – Simple, fast, standard library–oriented.
- **MySQL 8** – ACID, row locking (`SELECT ... FOR UPDATE`), proven at scale.

## How to run

Choose one: **with Docker** (app + MySQL in containers) or **without Docker** (Go + MySQL on your machine).

---

### Option A: With Docker

**Prerequisites:** Docker and Docker Compose.

**Steps:**

1. From the project root:
   ```bash
  ` docker-compose up --build`
   ```
2. Wait ~15 seconds for MySQL to start and run schema/seed automatically.
3. API is at **http://localhost:3002**

**Verify:**
```bash
curl "http://localhost:3002/api/v1/wallets/balance?user_id=1&asset_type_id=1"
```

- **App:** http://localhost:3002  
- **MySQL:** localhost:3306 (user `root`, password `root`, database `wallet_db`)

To stop: `docker-compose down` (or `docker-compose down`). Data is kept in a Docker volume; add `-v` to remove it.

---

### Option B: Without Docker

**Prerequisites:** Go 1.24+ and MySQL 8 running on your machine.

**1. Create the database and load schema + seed (once):**

```bash
mysql -u root -p < sql/schema.sql
mysql -u root -p < sql/seed.sql
```

Or use the setup script (prompts for password):
```bash
chmod +x setup.sh
./setup.sh -h 127.0.0.1 -P 3306 -u root -p
```

**2. Run the app:**

```bash
# Default: port 3002, DSN root:root@tcp(127.0.0.1:3306)/wallet_db
./run_local.sh
# or:
go run ./cmd/server
```

If your MySQL user/password/port differ:
```bash
export MYSQL_DSN="root:yourpassword@tcp(127.0.0.1:3306)/wallet_db?parseTime=true&loc=UTC"
export PORT=3002   # optional
go run ./cmd/server
```

**3. API is at http://localhost:3002**

*Optional:* Run only the app in Docker but connect to MySQL on your host (e.g. Mac/Windows):
```bash
MYSQL_DSN="root:yourpassword@tcp(host.docker.internal:3306)/wallet_db?parseTime=true&loc=UTC" docker compose run --rm -p 3002:3002 -e PORT=3002 app
```
(Ensure schema/seed have been run on that MySQL first.)

---

## API examples

**Balance**
```bash
curl "http://localhost:3002/api/v1/wallets/balance?user_id=1&asset_type_id=1"
```

**Top-up** (user buys credits; system → user)
```bash
curl -X POST http://localhost:3002/api/v1/wallets/topup \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: topup-$(uuidgen)" \
  -d '{"user_id":1,"asset_type_id":1,"amount":100}'
```

**Bonus** (e.g. referral; system → user)
```bash
curl -X POST http://localhost:3002/api/v1/wallets/bonus \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: bonus-$(uuidgen)" \
  -d '{"user_id":1,"asset_type_id":1,"amount":50}'
```

**Spend** (user buys in-app item; user → system)
```bash
curl -X POST http://localhost:3002/api/v1/wallets/spend \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: spend-$(uuidgen)" \
  -d '{"user_id":1,"asset_type_id":1,"amount":30,"reference":"item_123"}'
```

All mutation endpoints require the `Idempotency-Key` header. Reusing the same key returns the same transaction without applying it again.

## Concurrency strategy

- **Row locking**: For each transfer we lock the two involved accounts using `SELECT ... FOR UPDATE` inside a transaction.
- **Lock ordering**: Account IDs are sorted and locked in **ascending order** (see `repository.SortAccountIDsForLock`). This guarantees a global order so concurrent transfers never deadlock.
- **Balance check**: After locking, we re-check balance (and idempotency) so we never over-debit or double-apply.

Details and how to verify: [docs/CONCURRENCY.md](docs/CONCURRENCY.md).

**Documentation** in the **`docs/`** folder: [CONCURRENCY.md](docs/CONCURRENCY.md), [FollowUp.md](docs/FollowUp.md) (Kafka for high-volume rewards, denormalized vs normalized schema), [DEPLOY-RENDER.md](docs/DEPLOY-RENDER.md), [RAILWAY-SETUP.md](docs/RAILWAY-SETUP.md).

## Project layout

```
cmd/server/           – main entrypoint
internal/
  config/             – env config (PORT, MYSQL_DSN)
  models/             – domain types
  repository/         – MySQL (accounts, transactions, ledger, lock order)
  service/            – wallet logic (topup, bonus, spend) + concurrent test
  handler/            – HTTP handlers
sql/
  schema.sql          – DB schema
  seed.sql            – seed data
docs/                 – design and follow-up docs
  CONCURRENCY.md      – concurrency design and verification
  FollowUp.md         – Kafka for scale, denormalized vs normalized schema
  DEPLOY-RENDER.md    – deploy on Render with external MySQL
  RAILWAY-SETUP.md    – create wallet_db on Railway MySQL
setup.sh              – run schema + seed
run_local.sh          – run app locally (default port 3002)
Dockerfile
docker-compose.yml
```

## Environment

| Variable     | Default | Description        |
|-------------|---------|--------------------|
| `PORT`      | `3002`  | Server port        |
| `MYSQL_DSN` | see below | MySQL connection string |

Default DSN: `root:root@tcp(127.0.0.1:3306)/wallet_db?parseTime=true&loc=UTC`

## Verifying concurrency

Run the concurrent-spend test (requires DB and sufficient balance for user 1 / asset 1):

```bash
export MYSQL_DSN="root:root@tcp(127.0.0.1:3306)/wallet_db?parseTime=true&loc=UTC"
go test -v -run TestConcurrentSpend ./internal/service/
```

See [docs/CONCURRENCY.md](docs/CONCURRENCY.md) for manual curl-based verification.

## License

MIT