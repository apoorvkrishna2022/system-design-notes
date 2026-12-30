# Retry with exponential backoff, jitter and a retry budget

**Problem.** Networks blip. Retrying fixes blips, but naive retrying turns a struggling server into a dead one.

```
try -> fail -> wait ~100ms -> fail -> wait ~200ms -> fail -> wait ~400ms ...
                jitter: wait a random time in [0, that]
budget: retries may only be ~10% of real traffic
```

Run: `go run ./design-patterns/resilience/retry-backoff-jitter`. Files: `retry.go`, `main.go`.

**Use it** for transient errors (connection reset, 503, throttling) on **idempotent** operations.

**When not.** Permanent errors (most 4xx); non-idempotent writes without an idempotency key; at several layers at once, since 3 tries at each of 3 layers is 27 calls. Retry at one layer.

**Idiomatic Go.** A small `for` loop with `select` on `ctx.Done()` and `time.After`, as here. `net/http`'s Transport already retries some idempotent requests on reused connections that died.

**Related.** `circuit-breaker` stops calling altogether; retry budget only limits the extra calls.

**Reading.** [AWS Builders' Library: Timeouts, retries, and backoff with jitter](https://aws.amazon.com/builders-library/timeouts-retries-and-backoff-with-jitter), [Google SRE: Addressing Cascading Failures](https://sre.google/sre-book/addressing-cascading-failures/)
