# Structured concurrency (errgroup)

**Problem.** A request starts three checks; one fails, the handler returns, the other two keep running with no owner.

    parent --+-- child A (fails) --> cancel ctx
             +-- child B  <-- cancelled
             +-- child C  <-- cancelled
    parent.Wait() returns only when all children have exited

Run: `go run ./design-patterns/concurrency/structured-concurrency`.

**Use when** sub-tasks belong to one request and all must succeed.
**Avoid when** you want partial results (see `../fan-out-fan-in`) or work that must outlive the request (hand it to a queue). Limitation: cancellation is cooperative; a child that ignores `ctx` still delays `Wait`.
**Idiomatic Go.** [`golang.org/x/sync/errgroup`](https://pkg.go.dev/golang.org/x/sync/errgroup) (not stdlib) with `WithContext` and `SetLimit`. This version also converts panics to errors.
**vs `sync.WaitGroup`:** WaitGroup only waits; this also propagates errors and cancels.
**Seen in** Python `asyncio.TaskGroup`, Java structured task scopes, Kotlin coroutine scopes.
