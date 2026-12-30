# Hedged requests

**Problem.** Most calls are fast, a few are very slow, and a page that fans out to many backends almost always hits one of the slow ones.

```
t=0     ask replica A
t=30ms  no answer: also ask replica B
first answer wins, the other is cancelled
```

Run: `go run ./design-patterns/resilience/hedged-requests`. Files: `hedge.go`, `main.go`.

**Use it** for idempotent reads with replicas and a long latency tail. Set the delay around the 95th percentile so only a few percent of calls are duplicated.

**When not.** Writes without idempotency; a system already overloaded (hedging adds load, so cap it with a budget); no independent replica.

**Versus retry.** A retry waits for failure; a hedge does not wait for the first attempt to finish.

**Real systems / Go.** Described in Dean and Barroso, "The Tail at Scale"; gRPC has a hedging policy. In Go it is this `select` over a result channel with `context` cancellation.

**Reading.** [The morning paper summary](https://blog.acolyer.org/2015/01/15/the-tail-at-scale/), [gRPC: Request hedging](https://grpc.io/docs/guides/request-hedging)
