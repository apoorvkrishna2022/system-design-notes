# Future / promise

**Problem.** A product page needs name, price, and rating from three services; calling them in turn adds up the latencies.

    Async(fn) --> Future (read side)  <--- Get(ctx), many readers
                    ^
                  Promise (write side, first Resolve wins)

Run: `go run ./design-patterns/concurrency/future-promise`.

**Use when** you want to start work now and need the result later, or someone else completes it (a webhook).
**Avoid when** you have a stream of values (use a channel) or only fire-and-wait (use `WaitGroup` / `errgroup`). Criticism: long `Then` chains hide control flow, and an ignored future swallows its error.
**Idiomatic Go.** Usually no type at all: a goroutine and a channel of size 1, or blocking code under `errgroup`. `sync.OnceValues` covers the lazy, compute-once case.
**Seen in** JavaScript `Promise`, Java `CompletableFuture`, Python `asyncio.Future`.
