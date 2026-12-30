# Worker pool

**Problem.** An image service starts a goroutine per upload. A burst of 500 uploads means 500 decoded bitmaps in memory at once.

    Submit -> [ bounded queue ] -> worker 1..N -> result/error

Run: `go run ./design-patterns/concurrency/worker-pool` (from `prototypes/`).

**Use when** tasks are independent and you must cap CPU, memory, or connections.
**Avoid when** the work is trivial, or all you need is a concurrency limit: a semaphore is less code. Common criticism: pools ported from thread-based languages are often unnecessary in Go, where goroutines are cheap. A wrong size either starves or overloads, and jobs that wait on other jobs in the same pool can deadlock.
**Idiomatic Go.** `for job := range ch` in N goroutines (as here), or `errgroup.Group.SetLimit`.
**Seen in** background job systems such as Sidekiq and Celery, which run a configured number of workers against a queue; `database/sql` caps open connections with `SetMaxOpenConns`.
