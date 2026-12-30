# Fallback (graceful degradation)

**Problem.** A non-essential dependency fails and takes the whole page with it, although a worse answer would have been fine.

```
live service --fail--> last good cached answer --miss--> static default
```

Run: `go run ./design-patterns/resilience/fallback`. Files: `fallback.go`, `main.go`.

**Use it** where stale or generic is acceptable: recommendations, avatars, search suggestions.

**When not / criticism.** Never fake success for payments, auth or inventory. Fallback paths run rarely, so they rot and can add load exactly when things are bad; Amazon argues for investing in the primary path instead. Always mark and alert on degraded responses, or an outage goes unnoticed.

**Idiomatic Go.** Usually just `if err != nil { return cached }` in the service; the generic chain is worthwhile only with several sources.

**Reading.** [AWS: Avoiding fallback in distributed systems](https://aws.amazon.com/builders-library/avoiding-fallback-in-distributed-systems), [Google Cloud: Design for graceful degradation](https://docs.cloud.google.com/architecture/framework/reliability/graceful-degradation)
