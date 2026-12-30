# Optimistic concurrency control (compare-and-swap)

**Problem.** Two requests read the same balance, both subtract, and the second write erases the first.

    load (v7) -> decide -> save if version still v7 -> ok
                                      else reload and retry

Run: `go run ./design-patterns/concurrency/optimistic-locking`.

**Use when** conflicts are rare and holding a lock during business logic or a user's think time is unacceptable.
**Avoid when** many writers hit one row: retries pile up and waste work; use a pessimistic lock (`SELECT ... FOR UPDATE`), an atomic `UPDATE ... SET cents = cents - ? WHERE cents >= ?`, or a queue. Retries must not repeat side effects such as charging a card.
**Idiomatic Go.** `atomic.CompareAndSwap*` in memory; a version column in the database.
**Seen in** HTTP `ETag` with `If-Match`; Kubernetes `resourceVersion`; ORM `@Version` fields.
