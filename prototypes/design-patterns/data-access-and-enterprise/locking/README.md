# Optimistic and Pessimistic Locking

**Problem.** Two requests read "seat free", both write, one seat is sold twice.

    Optimistic:  read v=0 ... UPDATE WHERE version=0 -> 0 rows? re-read, retry
    Pessimistic: lock(seat) -> read -> write -> unlock   (others wait)

Run: `go run ./design-patterns/data-access-and-enterprise/locking`
Read: `optimistic.go`, then `pessimistic.go`.

## When to use
Optimistic: conflicts rare, reads dominate, or the user thinks between read and write (HTTP ETag + `If-Match`).
Pessimistic: conflicts frequent, or redoing the work is expensive.

## When NOT to use / criticism
- Optimistic under a hot row wastes work and can starve a writer.
- Pessimistic costs throughput, risks deadlock (take locks in a fixed order), and across processes a lease can expire while its holder still believes it owns it; storage must check a fencing token.
- If one statement can do it (`SET stock = stock - 1 WHERE stock > 0`), use that and neither pattern.

## Idiomatic Go
In one process: `sync.Mutex`, or `atomic.CompareAndSwap` for the optimistic form. With a database: a `version` column checked via `RowsAffected`, or `SELECT ... FOR UPDATE` inside a `sql.Tx`.

## Seen in real systems
DynamoDB recommends version numbers with conditional writes ([AWS docs](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/BestPractices_OptimisticLocking.html)).
Sources: [Optimistic Offline Lock](https://martinfowler.com/eaaCatalog/optimisticOfflineLock.html), [Pessimistic Offline Lock](https://martinfowler.com/eaaCatalog/pessimisticOfflineLock.html)
