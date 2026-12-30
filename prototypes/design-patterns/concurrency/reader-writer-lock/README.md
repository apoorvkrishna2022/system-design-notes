# Reader-writer lock

**Problem.** Feature flags are read on every request and changed a few times a day, yet one mutex makes readers queue behind each other.

    readers: R R R R  (share)      writer: [ W ]  (alone)
    waiting writer => new readers queue (no writer starvation)

Run: `go run ./design-patterns/concurrency/reader-writer-lock`.

**Use when** reads dominate AND the read section is long enough to benefit.
**Avoid when** critical sections are tiny: the extra bookkeeping and cache-line contention can make it slower than a plain mutex. Benchmark first. Recursive read locking deadlocks, and you cannot upgrade a read lock to a write lock.
**Idiomatic Go.** `sync.RWMutex` (use it in real code); for rarely replaced config, `atomic.Pointer` to an immutable map needs no lock for readers.
**Seen in** [`sync.RWMutex`](https://pkg.go.dev/sync#RWMutex), which documents that a blocked `Lock` excludes new readers; database shared/exclusive row locks are the same idea.
