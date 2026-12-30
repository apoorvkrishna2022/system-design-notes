# Concurrency patterns

One folder per pattern. Each demo shows the pain first, then the fix, with numbers measured at run time.
From `prototypes/`: `go run ./design-patterns/concurrency/<folder>` and `go test -race ./design-patterns/concurrency/...`

| Folder | Scenario | How to tell it apart |
|---|---|---|
| worker-pool | image thumbnails | fixed set of goroutines execute jobs (limit = number of executors) |
| semaphore | provider concurrency limit | permits only; the caller's own goroutine does the work |
| producer-consumer | receipt queue | about the bounded buffer and backpressure between two speeds |
| pipeline | settlement file | ordered stages, each with a different job |
| fan-out-fan-in | travel price search | same kind of job in parallel, merged; partial results are fine |
| structured-concurrency | order checks | different jobs, all must succeed; first error cancels the rest |
| future-promise | product page | a handle to one value that arrives later |
| single-flight | cache stampede | many callers, one execution, same key |
| monitor-object | DB connection pool | private state plus "wait until condition" under one lock |
| reader-writer-lock | feature flags | many readers or one writer |
| lock-striping | per-key counters | many locks over partitions of one structure |
| optimistic-locking | wallet withdrawals | no lock held while deciding; version check, then retry |
| actor-model | bank account | state owned by one goroutine, reached only by messages |
| reactor | mini key-value server | one loop reacts to socket readiness |
| graceful-shutdown | deploying checkout | cancel and drain in the right order |

All mechanisms are hand-written for learning. Where a library version exists, each README says which to use in real code.

Related names not built separately: half-sync/half-async and leader/followers, listed with others in the [POSA2 concurrency patterns](https://www.dre.vanderbilt.edu/~schmidt/POSA/POSA2/conc-patterns.html).
