# Semaphore

**Problem.** A provider allows 5 concurrent calls; 50 checkouts fire at once and most are rejected.

    goroutines -> Acquire(n) -> [ N permits ] -> call -> Release(n)
                      FIFO wait queue when empty

Run: `go run ./design-patterns/concurrency/semaphore`.

**Use when** you must cap concurrency on a resource, possibly with different costs per caller.
**Avoid when** you need a rate (calls per second): that is a rate limiter, not a semaphore. Criticism: a forgotten `Release` leaks permits forever, so always `defer` it.
**Idiomatic Go.** For weight 1, `sem := make(chan struct{}, 5)`; send to acquire, receive to release. For weights and contexts, `golang.org/x/sync/semaphore` (not stdlib).
**vs mutex:** a mutex is a semaphore of 1 with an owner. **vs worker pool:** the caller's own goroutine does the work.
**Seen in** connection limits such as `database/sql`'s `SetMaxOpenConns`; Java `java.util.concurrent.Semaphore`.
