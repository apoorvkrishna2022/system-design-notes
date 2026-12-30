# Single-flight (request coalescing)

**Problem.** A popular cache key expires and 500 requests hit the database at once (cache stampede).

    caller 1 --> fn() ----------> result ---> caller 1
    caller 2..N --> wait on same call ------> callers 2..N

Run: `go run ./design-patterns/concurrency/single-flight`.

**Use when** identical, idempotent reads arrive concurrently and are expensive.
**Avoid when** calls have side effects or per-user results (the key must capture everything that changes the answer). Criticism: one slow or failed leader makes every follower slow or failed, and it only deduplicates within one process.
**Idiomatic Go.** [`golang.org/x/sync/singleflight`](https://pkg.go.dev/golang.org/x/sync/singleflight) (not stdlib), which also offers `DoChan` and `Forget`. This version turns a panic into an error and omits those.
**vs `sync.Once`:** Once runs a function one time ever; single-flight once per in-flight period per key.
**Seen in** [groupcache](https://github.com/golang/groupcache), which coalesces concurrent loads of a key.
