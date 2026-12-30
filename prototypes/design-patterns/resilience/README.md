# Resilience patterns

One runnable folder per pattern. From `prototypes/`: `go run ./design-patterns/resilience/<name>` and `go test -race ./design-patterns/resilience/...`. Standard library only; tests use `testing/synctest` (fake clock) for timing.

Each folder has the pattern in its own file, `main.go` (without, then with) and tests. The code is deliberately flat (`package main`): these are single mechanisms, so repository/service layers would add only ceremony.

| Pattern | In one line / how to tell it apart |
|---|---|
| [timeout](timeout/) | limits how long *one* wait lasts |
| [deadline-propagation](deadline-propagation/) | one time budget shared by the *whole call chain* |
| [retry-backoff-jitter](retry-backoff-jitter/) | try again *after* a failure, spread out and budgeted |
| [hedged-requests](hedged-requests/) | try again *before* a failure, because it is slow |
| [idempotency-key](idempotency-key/) | makes retrying a write safe |
| [circuit-breaker](circuit-breaker/) | stops calling a dependency that *keeps failing* |
| [bulkhead](bulkhead/) | caps *concurrency per dependency* so one cannot take all |
| [fallback](fallback/) | returns a worse answer instead of an error |
| [rate-limiting](rate-limiting/) | *per-client* quota over time |
| [load-shedding](load-shedding/) | server *rejects* by priority when *itself* overloaded |
| [backpressure](backpressure/) | consumer *slows the producer* instead of rejecting |
| [health-check](health-check/) | stop routing to instances that cannot serve |
| [graceful-shutdown](graceful-shutdown/) | stop an instance without losing in-flight work |
| [cache-aside](cache-aside/) | *app* loads on miss, invalidates on write |
| [read-through](read-through/) | *cache* loads on miss |
| [write-through](write-through/) | write DB and cache *before* acknowledging |
| [write-behind](write-behind/) | acknowledge first, write DB *later* |
| [refresh-ahead](refresh-ahead/) | serve stale, reload in background |
| [request-coalescing](request-coalescing/) | concurrent identical requests share one execution |

A typical outbound call, outermost first: deadline, then retry (with budget), then circuit breaker, then bulkhead, then per-attempt timeout.

Related patterns that may live under other categories: queue-based load levelling, dead-letter queue, leader election, saga/compensating transaction.
