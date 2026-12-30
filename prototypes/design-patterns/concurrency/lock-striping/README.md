# Lock striping

**Problem.** One mutex over a counter map serialises requests that have nothing to do with each other.

    key -> hash(key) % N -> stripe[i] { mutex, map }

Run: `go run ./design-patterns/concurrency/lock-striping`.

**Use when** a lock is measurably contended and keys are independent.
**Avoid when** you need consistent operations across all keys (you must lock every stripe, in a fixed order), or one key is hot: it still lands on one lock. Profile the mutex before doing this.
**Idiomatic Go.** `sync.Map` for keys written once and read often, or disjoint per goroutine; `atomic.Int64` per key for pure counters.
**Seen in** Java's `ConcurrentHashMap` (early versions used segment locks); sharded in-memory caches. Same idea as database sharding, at the scale of one process.
