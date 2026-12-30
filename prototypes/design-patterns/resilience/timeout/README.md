# Timeout

**Problem.** A dependency that hangs is worse than one that fails: each waiting caller holds a goroutine, a connection and memory until the whole service is stuck.

```
caller --request--> gateway (hung)
   |<-- limit expires: stop waiting, cancel ctx, report "outcome unknown"
```

Run: `go run ./design-patterns/resilience/timeout` (from `prototypes/`). Files: `timeout.go`, `main.go`.

**Use it** on every network, disk, lock and queue wait. Pick the limit from measured latency (for example slightly above p99.9).

**Common mistakes.** No timeout at all; a limit so short that healthy slow requests fail and get retried; treating a timeout as "did not happen"; a fixed per-hop limit that exceeds the caller's (see `deadline-propagation`).

**Idiomatic Go.** `context.WithTimeout` and pass `ctx` down; `net/http`, `database/sql` and `net.Dialer` honour it. The wrapper here is only needed for code that does not accept a context. Also set `http.Client.Timeout` and the `http.Server` read/write timeouts: the zero value means no limit.

**Reading.** [AWS Builders' Library: Timeouts, retries, and backoff with jitter](https://aws.amazon.com/builders-library/timeouts-retries-and-backoff-with-jitter)
