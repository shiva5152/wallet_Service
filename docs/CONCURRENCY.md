# Concurrency & Race Condition Handling

## How We Ensure Correctness

### 1. Database transaction (ACID)
- Every **move** (topup, bonus, spend) runs inside a **single DB transaction** (`BEGIN` … `COMMIT`).
- Either all of these happen together, or none: insert transaction, insert ledger rows, update both account balances.
- No partial updates: if anything fails, `Rollback()` leaves the DB unchanged.

### 2. Row-level locking (`SELECT ... FOR UPDATE`)
- Before reading balances and updating them, we **lock** the two involved accounts inside the same transaction:
  ```sql
  SELECT ... FROM accounts WHERE id = ? FOR UPDATE
  ```
- Other transactions that need the same row **wait** until we commit or rollback.
- So we always read the **latest committed balance**, compute the new balance, and write it once. No “read-modify-write” race: the lock serializes access to each account.

### 3. Lock ordering (deadlock avoidance)
- We always lock accounts in **ascending ID order** (`SortAccountIDsForLock`).
- Example: Request A locks account 4 then 7; Request B locks account 7 then 4. Without ordering, A holds 4/wants 7 and B holds 7/wants 4 → deadlock.
- With ordering: both lock the smaller ID first (e.g. 4 then 7). So one request gets 4 then 7, the other waits for 4, then gets 4 and 7. No circular wait → no deadlock.

### 4. Balance check after lock
- We check `fromAcc.Balance >= amount` **after** acquiring the lock.
- So we never over-debit based on a stale read; we use the locked row’s balance.

### 5. Idempotency key
- Same key → we return the existing transaction and do not apply the move again.
- Prevents double-apply when the client or load balancer retries.

---

## Summary

| Mechanism              | What it prevents                          |
|------------------------|-------------------------------------------|
| DB transaction         | Partial updates, inconsistent ledger     |
| `SELECT ... FOR UPDATE`| Lost updates, wrong balance (race)        |
| Lock ordering          | Deadlocks                                 |
| Balance check after lock | Negative balance, over-spend          |
| Idempotency key        | Double-apply on retries                   |

Together, these ensure: **no negative balance, no lost or duplicate transactions, and no deadlocks** under concurrent load.

---

## How to Verify

### 1. Go integration test (recommended)

The test `TestConcurrentSpend` runs many concurrent spends from the same account and asserts the final balance is exactly `initial - (concurrency × amount)`. Any lost update or race would cause a wrong balance and fail the test.

```bash
# Ensure user 1 has at least 30 Gold (e.g. from seed + topup). Then:
export MYSQL_DSN="root:root@tcp(127.0.0.1:3306)/wallet_db?parseTime=true&loc=UTC"
go test -v -run TestConcurrentSpend ./internal/service/
```

If you see `PASS`, concurrency (locking + lock order) is working. If there were a race, you’d see a balance mismatch and `FAIL`.

### 2. Manual load test with curl

Run many spends in parallel and then check balance once.

```bash
# Give user 1 enough balance first (e.g. topup 500). Then run 20 parallel spends of 1:
for i in {1..20}; do
  curl -s -X POST http://localhost:3002/api/v1/wallets/spend \
    -H "Content-Type: application/json" -H "Idempotency-Key: load-$i" \
    -d '{"user_id":1,"asset_type_id":1,"amount":1,"reference":"load"}' &
done
wait
# Check balance; it should drop by exactly 20.
curl -s "http://localhost:3002/api/v1/wallets/balance?user_id=1&asset_type_id=1"
```
