# Follow-up: Scaling and schema evolution

This document outlines possible next steps for the wallet service: using **Kafka** for high-throughput reward flows (e.g. millions of transactions after game play) and **normalizing** the current denormalized schema (e.g. the `accounts` table). All design and architecture docs live in the **`docs/`** folder—see [Project layout](#docs-folder) below.

---

## 1. Kafka for high-throughput reward flows (e.g. game play rewards)

When the system must handle **millions of transactions** (e.g. rewarding many users after each game round or event), the current synchronous HTTP → MySQL path can become a bottleneck. **Apache Kafka** (or a similar event log) can be used to decouple ingestion from processing and scale consumers.

### Why Kafka helps

- **Throughput**: Ingest millions of reward events per second; consumers process at their own pace.
- **Backpressure**: If MySQL or the wallet service is slow, events stay in the log instead of failing or timing out.
- **Replay**: Events can be replayed for reprocessing, debugging, or new consumers (e.g. analytics).
- **Decoupling**: Game servers (or reward services) only publish events; the wallet service consumes and applies them asynchronously.

### Suggested flow (game play reward system)

1. **Producers** (game servers / reward service): On game end or reward trigger, publish to a topic, e.g. `wallet.rewards`, with payload such as:
   - `user_id`, `asset_type_id`, `amount`, `reference` (e.g. `game_session_id`), and an **idempotency key** (e.g. `game_session_id + user_id + reward_type`).

2. **Topic**: e.g. `wallet.rewards` (partitioned by `user_id` or `account_id` to preserve ordering per user and allow parallel consumers).

3. **Consumers** (wallet service): Consume in batches, deduplicate by idempotency key, then apply the same business logic as today (e.g. “bonus” flow: debit system account, credit user account, write ledger). Idempotency keys ensure each reward is applied exactly once even if the consumer retries or replays.

4. **Database**: Same MySQL schema and double-entry logic; the only change is that writes are driven by Kafka consumption instead of HTTP. You can keep a single consumer group for strong consistency, or shard by user/partition and use per-account locking as today.

### Implementation notes

- Use **idempotency keys** in the event payload and check them in the wallet service (e.g. in `transactions.idempotency_key`) before applying.
- Consider **batch processing**: consume N events, open one or few transactions, apply in bulk where possible to reduce DB round-trips.
- Monitoring: consumer lag, dead-letter topic for failed events, and alerting on duplicate or invalid events.

This keeps the current wallet semantics (double-entry, ACID) while scaling ingestion via Kafka; the **`docs/`** folder can later hold a dedicated doc (e.g. `KAFKA-REWARDS.md`) with topic design and consumer implementation details.

---

## 2. Denormalized vs normalized schema (e.g. accounts table)

The current schema is intentionally **denormalized in places** for simplicity and read performance. The main example is the **`accounts`** table.

### Current design: denormalized `accounts`

- **`accounts`** holds one row per (user, asset_type) with a **`balance`** column. The balance is updated on every transaction (top-up, bonus, spend).
- **Source of truth** for correctness is the **`ledger_entries`** table (double-entry debit/credit). The `accounts.balance` is a **cached/denormalized** value for fast reads (e.g. “what is this user’s balance?” without summing the ledger).

So we have:

- **Denormalized**: `accounts.balance` — simple, one row per account, fast balance reads.
- **Normalized / source of truth**: `ledger_entries` (and `transactions`) — full audit trail; balance can be recomputed by summing ledger entries per account.

### Why this is simple

- Balance queries are a single row read: `SELECT balance FROM accounts WHERE user_id = ? AND asset_type_id = ?`.
- No need to aggregate over the ledger for every read. Writes stay in one transaction: update ledger + update `accounts.balance`.

### How to normalize (optional evolution)

If we wanted a **more normalized** structure:

1. **Keep ledger as source of truth**: Do not store `balance` on `accounts`; treat `accounts` as a pure dimension table (user_id, asset_type_id, type, created_at, updated_at).
2. **Derive balance**: Compute balance as `SUM(amount * sign)` over `ledger_entries` for that account (with a consistent convention for debit/credit). This removes redundancy but makes every balance read an aggregation (or a materialized view / cache).
3. **Hybrid (recommended for scale)**: Keep the current denormalized `accounts.balance` as a **materialized cache** maintained in the same transaction as the ledger. So we stay “normalized” in spirit (ledger is truth) but “denormalized” for performance (balance column). This is what we have today.

So the **accounts table** is a deliberate denormalization for simplicity and performance; the design can be documented as “balance is derived from the ledger and materialized in `accounts` for reads.” A future doc in **`docs/`** (e.g. `SCHEMA-EVOLUTION.md`) can describe a fully normalized variant and migration steps if needed.

---

## Docs folder
