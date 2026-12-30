# Rate limiting

**Problem.** One client can consume everyone's capacity or run up a bill.

```
bucket: [o o o o o]  refills at R tokens/sec; each request takes one; empty => 429
```

Run: `go run ./design-patterns/resilience/rate-limiting`. Files: `limiter.go`, `main.go`.

This is the short pattern view; chapter `04. Rate Limiter` covers more algorithms and the distributed case.

**Use it** on public APIs, login attempts, expensive operations.

**When not / criticism.** Per-instance limits multiply with the number of instances; a shared store (e.g. Redis) adds a hop. Limits set by guesswork hurt legitimate bursts. Idle per-client entries must be evicted (skipped here).

**Idiomatic Go.** `golang.org/x/time/rate` is a token bucket; wrap it in middleware, return 429 with `Retry-After`.

**Versus throttling/shedding.** Rate limiting is a per-client quota; load shedding reacts to the server's own load. Azure calls the pattern "Throttling".

**Reading.** [Azure cloud design patterns](https://learn.microsoft.com/en-ca/azure/architecture/patterns)
