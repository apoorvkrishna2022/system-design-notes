# Request coalescing (singleflight)

**Problem.** A hot key expires and hundreds of requests run the same expensive query at once (cache stampede).

```
500 callers --same key--> 1 query --> result shared with all 500
```

Run: `go run ./design-patterns/resilience/request-coalescing`. Files: `singleflight.go`, `main.go`.

**Use it** in front of expensive idempotent reads with hot keys.

**When not.** Writes; results that differ per caller (the key must include the user when data is private). Everyone shares the leader's latency and error; this version also has no per-waiter cancellation. It only works within one process.

**Idiomatic Go.** `golang.org/x/sync/singleflight` (use it in real code; `DoChan` lets callers give up). `groupcache` uses the same idea.

**Reading.** [singleflight write-up](https://dev.to/gabrielanhaia/singleflight-in-go-collapsing-duplicate-work-under-load-5f9h)
